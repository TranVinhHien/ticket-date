import { Component, inject, OnInit, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { OrderApiService } from '../../services/order-api.service';
import { PaymentApiService } from '../../services/payment-api.service';
import { OrderResponse } from '../../core/models/order.model';
import { PaymentProviderResponse, PaymentTransactionResponse } from '../../core/models/payment.model';
import { CountdownTimerComponent } from '../../shared/components/countdown-timer/countdown-timer.component';
import { LoadingSkeletonComponent } from '../../shared/components/loading-skeleton/loading-skeleton.component';
import { ErrorStateComponent } from '../../shared/components/error-state/error-state.component';

@Component({
  selector: 'app-ticket-detail-page',
  standalone: true,
  imports: [
    CommonModule,
    FormsModule,
    RouterLink,
    CountdownTimerComponent,
    LoadingSkeletonComponent,
    ErrorStateComponent
  ],
  template: `
    <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
      <!-- Back Navigation -->
      <div class="mb-6">
        <a routerLink="/my-tickets" class="inline-flex items-center gap-2 text-sm font-semibold text-[#5A6275] hover:text-[#1B4BFF] transition-colors">
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
          </svg>
          <span>Quay lại vé của tôi</span>
        </a>
      </div>

      @if (loading()) {
        <app-loading-skeleton type="detail" />
      } @else if (error()) {
        <app-error-state [message]="error()!" (retryClicked)="loadOrder()" />
      } @else if (order()) {
        <div class="bg-white rounded-2xl p-6 sm:p-8 border border-[#E1E5EE] space-y-7">
          <!-- Order Header -->
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-6 border-b border-dashed border-[#E1E5EE]">
            <div>
              <span class="text-xs font-semibold text-[#1B4BFF] block mb-1">Chi tiết đơn hàng</span>
              <div class="flex flex-wrap items-center gap-3">
                <h1 class="font-display text-2xl sm:text-3xl font-bold text-[#121622] tracking-tight tabular-nums">
                  {{ order()?.order_code }}
                </h1>
                @if (order()?.status === 'PENDING') {
                  <span class="px-3 py-1 rounded-lg text-xs font-semibold bg-[#FEF3C7] text-[#92400E] border border-[#FDE68A]">
                    Chờ thanh toán (Payment chưa tích hợp)
                  </span>
                } @else {
                  <span class="px-3 py-1 rounded-lg text-xs font-semibold bg-[#F0FDFA] text-[#115E59] border border-[#99F6E4]">
                    {{ order()?.status }}
                  </span>
                }
              </div>
              <span class="text-xs text-[#5A6275] block mt-1 tabular-nums">Khởi tạo lúc {{ formatDateTime(order()?.created_at) }}</span>
            </div>

            <!-- Countdown Timer if PENDING or RESERVED -->
            @if (order()?.status === 'PENDING' || order()?.status === 'RESERVED') {
              <div>
                <app-countdown-timer [expiresAt]="order()?.expires_at" />
              </div>
            }
          </div>

          <!-- Order Items Table -->
          <div>
            <h3 class="font-display text-base font-bold text-[#121622] mb-4">Danh sách vé</h3>
            <div class="rounded-xl border border-[#E1E5EE] overflow-x-auto">
              <table class="w-full text-left text-sm">
                <thead class="bg-[#F5F6F8] text-xs font-semibold text-[#5A6275] border-b border-[#E1E5EE]">
                  <tr>
                    <th class="py-3 px-4">Loại vé / SKU</th>
                    <th class="py-3 px-4 text-center">Số lượng</th>
                    <th class="py-3 px-4 text-right">Đơn giá</th>
                    <th class="py-3 px-4 text-right">Thành tiền</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-dashed divide-[#E1E5EE]">
                  @for (item of order()?.items; track item.id) {
                    <tr>
                      <td class="py-4 px-4">
                        <span class="font-semibold text-[#121622] block">{{ item.ticket_type_name }}</span>
                        <span class="text-xs text-[#5A6275]">{{ item.sku }}</span>
                      </td>
                      <td class="py-4 px-4 text-center font-bold text-[#121622] tabular-nums">{{ item.quantity }}</td>
                      <td class="py-4 px-4 text-right font-medium text-[#5A6275] tabular-nums">{{ formatCurrency(item.unit_price) }}</td>
                      <td class="py-4 px-4 text-right font-bold text-[#121622] tabular-nums">{{ formatCurrency(item.subtotal) }}</td>
                    </tr>
                  }
                </tbody>
                <tfoot class="bg-[#F5F6F8] font-bold border-t border-[#E1E5EE]">
                  <tr>
                    <td colspan="3" class="py-4 px-4 text-[#121622]">Tổng thanh toán</td>
                    <td class="py-4 px-4 text-right font-display text-lg text-[#1B4BFF] font-bold tabular-nums">
                      {{ formatCurrency(order()?.total_amount || 0) }}
                    </td>
                  </tr>
                </tfoot>
              </table>
            </div>
          </div>

          <!-- Payment Action for RESERVED orders -->
          @if (order()?.status === 'RESERVED') {
            <div class="p-4 sm:p-5 rounded-xl bg-[#F0F4FF] border border-[#C7D7FE] flex flex-col sm:flex-row sm:items-center justify-between gap-4">
              <div class="flex-1">
                <span class="text-sm font-bold text-[#121622] block">Đơn hàng đã giữ chỗ thành công</span>
                <span class="text-xs text-[#5A6275] block mt-0.5">Chọn cổng thanh toán và nhấn Thanh toán để khởi tạo giao dịch.</span>
                @if (providers().length > 0) {
                  <div class="mt-3">
                    <select
                      [ngModel]="selectedProviderId()"
                      (ngModelChange)="selectedProviderId.set($event)"
                      class="px-3 py-2 rounded-lg text-xs font-semibold bg-white border border-[#C7CEDE] text-[#121622]">
                      @for (p of providers(); track p.id) {
                        <option [value]="p.id">{{ p.name }} ({{ p.code }})</option>
                      }
                    </select>
                  </div>
                }
                @if (paymentMessage()) {
                  <p class="text-xs font-semibold text-[#0D9488] mt-2">{{ paymentMessage() }}</p>
                }
                @if (paymentError()) {
                  <p class="text-xs font-semibold text-[#DC2626] mt-2">{{ paymentError() }}</p>
                }
              </div>

              <button
                type="button"
                (click)="payOrder()"
                [disabled]="paying() || !selectedProviderId()"
                class="px-5 py-2.5 rounded-xl text-sm font-semibold bg-[#1B4BFF] text-white hover:bg-[#143AD6] disabled:opacity-50 disabled:cursor-not-allowed transition-colors shrink-0">
                {{ paying() ? 'Đang xử lý...' : 'Thanh toán' }}
              </button>
            </div>
          }

          <!-- E-ticket Information Banner -->
          <div class="p-4 sm:p-5 rounded-xl bg-[#F5F6F8] border border-[#E1E5EE] text-[#121622] text-xs flex items-start gap-3">
            <svg class="w-5 h-5 text-[#1B4BFF] shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 5v2m0 4v2m0 4v2M5 5a2 2 0 00-2 2v3a2 2 0 110 4v3a2 2 0 002 2h14a2 2 0 002-2v-3a2 2 0 110-4V7a2 2 0 00-2-2H5z" />
            </svg>
            <div>
              <span class="font-bold block mb-0.5">Thông tin vé điện tử</span>
              <span class="text-[#5A6275] leading-relaxed">Vé điện tử chính thức và mã QR check-in sẽ được hệ thống cung cấp sau khi đơn hàng được xác nhận thanh toán thành công qua cổng thanh toán (dự kiến tích hợp ở giai đoạn tiếp theo).</span>
            </div>
          </div>
        </div>
      }
    </div>
  `
})
export class TicketDetailPageComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly orderApi = inject(OrderApiService);
  private readonly paymentApi = inject(PaymentApiService);

  readonly order = signal<OrderResponse | null>(null);
  readonly providers = signal<PaymentProviderResponse[]>([]);
  readonly selectedProviderId = signal<string>('');
  readonly loading = signal<boolean>(true);
  readonly error = signal<string | null>(null);
  readonly paying = signal<boolean>(false);
  readonly paymentMessage = signal<string | null>(null);
  readonly paymentError = signal<string | null>(null);

  ngOnInit(): void {
    this.loadProviders();
    this.route.paramMap.subscribe(params => {
      const orderId = params.get('orderId');
      if (orderId) {
        this.loadOrder(orderId);
      }
    });
  }

  loadProviders(): void {
    this.paymentApi.listActiveProviders().subscribe({
      next: (res) => {
        const list = res.data || [];
        this.providers.set(list);
        if (list.length > 0 && !this.selectedProviderId()) {
          this.selectedProviderId.set(list[0].id);
        }
      }
    });
  }

  payOrder(): void {
    const currentOrder = this.order();
    const providerId = this.selectedProviderId();
    if (!currentOrder || currentOrder.status !== 'RESERVED' || !providerId) {
      return;
    }

    this.paying.set(true);
    this.paymentMessage.set(null);
    this.paymentError.set(null);

    this.paymentApi.createPaymentTransaction({
      order_id: currentOrder.id,
      provider_id: providerId,
      amount: currentOrder.total_amount,
      currency: currentOrder.currency || 'VND',
      idempotency_key: `pay-${currentOrder.id}`
    }).subscribe({
      next: (res) => {
        this.paying.set(false);
        const tx: PaymentTransactionResponse | undefined = res.data;
        this.paymentMessage.set(`Đã khởi tạo giao dịch thanh toán (${tx?.status || 'NOT_STARTED'}).`);
      },
      error: (err) => {
        this.paying.set(false);
        this.paymentError.set(err.message || 'Không thể khởi tạo giao dịch thanh toán.');
      }
    });
  }

  loadOrder(idOverride?: string): void {
    const id = idOverride || this.route.snapshot.paramMap.get('orderId');
    if (!id) return;

    this.loading.set(true);
    this.error.set(null);

    this.orderApi.getOrderById(id).subscribe({
      next: (res) => {
        this.loading.set(false);
        this.order.set(res.data);
      },
      error: (err) => {
        this.loading.set(false);
        this.error.set(err.message || 'Không thể tìm thấy thông tin chi tiết đơn hàng.');
      }
    });
  }

  formatDateTime(iso?: string): string {
    if (!iso) return '';
    return new Date(iso).toLocaleDateString('vi-VN', {
      weekday: 'short',
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  }

  formatCurrency(amount: number): string {
    return new Intl.NumberFormat('vi-VN', { style: 'currency', currency: 'VND' }).format(amount);
  }
}
