# Hướng dẫn Triển khai `ticket-date` lên Kubernetes với Helm

Bộ cấu hình trong `k8s/` được thiết kế theo mô hình **1 Helm Chart dùng chung + YAML-in-Secret** (tham khảo `smartpos-env` `sp-product-core-svc-v2`), cho phép dùng lại nguyên vẹn khi chuyển từ **KinD (Ubuntu local)** sang **Self-hosted K8s**, **AWS EKS**, hoặc **Azure AKS**.

---

## 1. Cài đặt công cụ & tạo cluster KinD trên Ubuntu

```bash
# 1. Cài kubectl
KUBECTL_VER=$(curl -L -s https://dl.k8s.io/release/stable.txt)
curl -LO "https://dl.k8s.io/release/${KUBECTL_VER}/bin/linux/amd64/kubectl"
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl
rm -f kubectl

# 2. Cài kind
curl -Lo ./kind https://kind.sigs.k8s.io/dl/v0.25.0/kind-linux-amd64
chmod +x ./kind
sudo mv ./kind /usr/local/bin/kind

# 3. Cài helm
curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash

# 4. Tạo cluster ticket-date (đã map port 80, 443, 30080)
kind create cluster --config k8s/kind-config.yaml
```

---

## 2. Cấu trúc thư mục `k8s/`

```text
k8s/
├── kind-config.yaml              # Cấu hình cluster KinD (port 80/443/30080 + ingress-ready=true)
├── Makefile                      # Các lệnh vận hành chuẩn (ENV=kind|aws-eks|azure-aks)
├── charts/ticket-service/        # 1 Helm Chart duy nhất cho mọi service & mọi Cloud
├── values/
│   ├── base/                     # Thông số cố định theo từng service (image, port HTTP/gRPC, RAM/CPU)
│   ├── kind/                     # Override cho KinD local (1 replica, NGINX Ingress localhost)
│   ├── aws-eks/                  # Override mẫu cho AWS EKS (ECR, IRSA, ALB, HPA, PDB)
│   └── azure-aks/                # Override mẫu cho Azure AKS (ACR, Workload Identity, nodeAffinity, HPA, PDB)
└── secrets/
    ├── .gitignore                # Chặn commit *.env.secret.k8s.yaml thật lên Git
    ├── external-secrets-example.yaml
    └── kind/*.env.secret.k8s.yaml.example
```

**Cơ chế map YAML Secret:**
- Mỗi service đọc file YAML trong Kubernetes `Secret` tên `<service>-secret` (key `app.yaml` trong `stringData`).
- Helm chart mount Secret đó vào `/app/config` (dưới dạng volume thư mục, không dùng `subPath` để tránh che mất `/app/server` hay `/app/permissions.json` và tự đồng bộ khi Secret thay đổi) đồng thời set `CONFIG_FILE=/app/config/app.yaml`.
- Service gọi nhau trong cluster dùng **K8s Service DNS** với port chuẩn hóa (`8080` cho HTTP và `50051` cho gRPC): `user-service:8080`, `event-service:8080` / `50051`, `inventory-service:8080` / `50051`, `order-service:8080` / `50051`, `payment-service:8080` / `50051`.

---

## 3. Cài NGINX Ingress Controller trên KinD

```bash
make -C k8s ingress-install
```

---

## 4. Chuẩn bị Postgres / Redis / Kafka trên Ubuntu host

Vì Pod chạy bên trong container Docker của KinD (bridge network `kind`), chúng **không thể** gọi `localhost` hay `127.0.0.1` của máy Ubuntu host — mà phải gọi qua **Gateway IP của Docker network `kind`** (thường là `172.18.0.1`) hoặc IP LAN của máy Ubuntu.

Kiểm tra IP gateway của `kind`:
```bash
docker network inspect kind -f '{{(index .IPAM.Config 0).Gateway}}'
```

Đảm bảo các dịch vụ chạy trên Ubuntu host cho phép kết nối từ dải Docker bridge (`172.16.0.0/12`):
1. **PostgreSQL**:
   - Đã tạo đủ 5 database: `user`, `ticket`, `inventory`, `order`, `payment` (và đã chạy schema/migrations nếu cần).
   - `postgresql.conf`: `listen_addresses = '*'` (hoặc thêm IP gateway `kind`).
   - `pg_hba.conf`: thêm dòng `host all all 172.16.0.0/12 scram-sha-256` (hoặc `md5`), sau đó `sudo systemctl reload postgresql`.
2. **Redis**:
   - `redis.conf`: `bind 0.0.0.0` (hoặc `127.0.0.1 <HOST_IP>`) và `protected-mode no` nếu không đặt password (khuyến nghị đặt `requirepass` và điền vào Secret).
3. **Kafka**:
   - `KAFKA_ADVERTISED_LISTENERS` phải quảng bá đúng địa chỉ mà Pod trong KinD tới được (ví dụ `PLAINTEXT://<HOST_IP>:9092`), nếu chỉ quảng bá `localhost:9092` thì client Go trong Pod sẽ không consume/produce được sau bước metadata handshake.
   - Mở firewall (nếu bật `ufw`): cho phép port `5432`, `6379`, `9092` từ `172.16.0.0/12`.

---

## 5. Tạo & Apply YAML Secrets cho KinD

Các file `k8s/secrets/kind/*.env.secret.k8s.yaml` đã được tạo sẵn từ `env/*.development.yaml` (giữ nguyên IP host `172.26.127.95` cho Postgres/Redis/Kafka và đổi giao tiếp nội bộ sang K8s Service DNS). Bạn có thể apply trực tiếp, hoặc chạy `init-secrets` để sinh lại với IP khác:

```bash
# (Tuỳ chọn) Sinh lại *.env.secret.k8s.yaml từ *.example theo Docker gateway IP của kind:
# make -C k8s init-secrets FORCE=1
# Hoặc chỉ định IP cụ thể:
# make -C k8s init-secrets HOST_IP=172.26.127.95 FORCE=1
```

Kiểm tra lại thông tin (`password`, `token.secret`, `aws`, `sepay`, `kafka.brokers`...) trong `k8s/secrets/kind/*.env.secret.k8s.yaml`, sau đó apply lên cluster:

```bash
make -C k8s apply-secrets ENV=kind
```

---

## 6. Kiểm tra Helm Chart & Triển khai lên KinD

```bash
# Kiểm tra cú pháp Helm chart & render thử toàn bộ manifest
make -C k8s lint
make -C k8s template ENV=kind
```

### Cách A — Pull image chuẩn theo commit từ Docker Hub (tự động cập nhật bởi CI trên nhánh `main`)
Khi bạn push code lên nhánh `main`, GitHub Actions (`.github/workflows/_be-service-cicd.yml`) sẽ build & push tag `main-<sha>` lên Docker Hub, đồng thời tự động commit tag đó vào `k8s/values/kind/<service>.yaml` (`[skip ci]`).

Trên máy Ubuntu KinD chỉ cần kéo code mới nhất và chạy deploy:
```bash
git pull origin main
make -C k8s deploy-all ENV=kind
# Hoặc chỉ deploy 1 service vừa thay đổi:
# make -C k8s deploy-svc SVC=order-service ENV=kind
# Hoặc ép 1 tag cụ thể:
# make -C k8s deploy-svc SVC=order-service ENV=kind IMAGE_TAG=main-abc1234
```

> **Lưu ý GitHub Branch Protection:** Nếu bạn bật rule khóa push trực tiếp lên nhánh `main`, nhớ cho phép `github-actions[bot]` (hoặc GitHub App/PAT) được bypass để bước `Update Helm image tag (main)` có thể commit cập nhật tag vào `k8s/values/kind/<service>.yaml`.

### Cách B — Build image local trên Ubuntu và nạp thẳng vào KinD
```bash
make -C k8s build-load
make -C k8s deploy-all ENV=kind IMAGE_TAG=local
# Hoặc cho riêng 1 service:
# make -C k8s build-load-svc SVC=order-service
# make -C k8s deploy-svc SVC=order-service ENV=kind IMAGE_TAG=local
```

### Kiểm tra trạng thái & test qua Ingress
```bash
make -C k8s status ENV=kind

# Test qua NGINX Ingress đã map ra hostPort 80 (trong k8s/kind-config.yaml)
curl -i http://localhost/health
curl -i http://localhost/api/v1/events
```

### Khi sửa cấu hình trong `*.env.secret.k8s.yaml`
```bash
make -C k8s apply-secrets ENV=kind
make -C k8s restart-svc SVC=order-service ENV=kind
# Hoặc restart toàn bộ:
# make -C k8s restart-all ENV=kind
```

---

## 7. Tái sử dụng cùng Helm Chart này trên AWS EKS / Azure AKS / Self-hosted K8s

Không cần sửa bất kỳ file nào trong `k8s/charts/ticket-service/` hay `k8s/values/base/`:

1. **Chuẩn bị file Secret cho môi trường mới**:
   - Tạo thư mục `k8s/secrets/aws-eks/` hoặc `k8s/secrets/azure-aks/` chứa `*.env.secret.k8s.yaml` trỏ về Managed DB (RDS / Azure Postgres), Managed Redis, Managed Kafka (MSK / Event Hubs).
   - Hoặc dùng **External Secrets Operator** (xem mẫu [external-secrets-example.yaml](secrets/external-secrets-example.yaml)) để đồng bộ key `app.yaml` từ AWS Secrets Manager / Azure Key Vault ra đúng K8s Secret `<service>-secret`.
2. **Chỉnh `values/aws-eks/` hoặc `values/azure-aks/`**:
   - Điền `image.registry` (ECR / ACR), domain thật trong `gateway.yaml`, ARN IAM Role (IRSA) hoặc Azure Workload Identity Client ID.
3. **Deploy bằng đúng `Makefile` (hoặc trỏ ArgoCD App-of-Apps tới `charts/ticket-service` + các file `values/`):**
   ```bash
   # AWS EKS
   make -C k8s apply-secrets ENV=aws-eks NAMESPACE=ticket-date-prod
   make -C k8s deploy-all ENV=aws-eks NAMESPACE=ticket-date-prod IMAGE_TAG=v1.0.0

   # Azure AKS
   make -C k8s apply-secrets ENV=azure-aks NAMESPACE=ticket-date-prod
   make -C k8s deploy-all ENV=azure-aks NAMESPACE=ticket-date-prod IMAGE_TAG=v1.0.0
   ```
