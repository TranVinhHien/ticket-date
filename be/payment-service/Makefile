run:
	go run server/main.go
unit-test:
	go test ./... -count=1
integration-test:
	go test ./... -count=1 && ([ ! -d internal/integration ] || go test -tags=integration ./internal/integration -count=1 -timeout=10m)
run-all: run unit-test integration-test

