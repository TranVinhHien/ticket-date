import {
  Component,
  DestroyRef,
  effect,
  inject,
  input,
  output,
  signal,
  OnInit
} from '@angular/core';
import { CommonModule } from '@angular/common';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { interval, Subscription, switchMap, catchError, EMPTY } from 'rxjs';
import { OrderResponse } from '../../../core/models/order.model';
import {
  PaymentProviderResponse,
  PaymentStatusEvent,
  PaymentTransactionResponse
} from '../../../core/models/payment.model';
import { OrderApiService } from '../../../services/order-api.service';
import { PaymentApiService } from '../../../services/payment-api.service';
import { CountdownTimerComponent } from '../countdown-timer/countdown-timer.component';

export interface OrderStatusLogEntry {
  timestamp: string;
  status: string;
  message: string;
  tone: 'info' | 'warning' | 'success' | 'error';
}

const ORDER_STATUS_META: Record<string, { label: string; message: string; tone: OrderStatusLogEntry['tone'] }> = {
  PENDING: {
    label: 'Đang xử lý',
    message: 'Đơn hàng đang được xử lý và kiểm tra giữ chỗ vé.',
    tone: 'warning'
  },
  RESERVED: {
    label: 'Đã giữ chỗ',
    message: 'Đơn hàng đã giữ chỗ thành công. Vui lòng chọn phương thức và thanh toán.',
    tone: 'info'
  },
  PAID: {
    label: 'Đã thanh toán',
    message: 'Thanh toán thành công! Vé của bạn đã được xác nhận.',
    tone: 'success'
  },
  CONFIRMED: {
    label: 'Đã xác nhận',
    message: 'Đơn hàng đã được xác nhận hoàn tất.',
    tone: 'success'
  },
  CANCELLED: {
    label: 'Đã hủy',
    message: 'Đơn hàng đã bị hủy.',
    tone: 'error'
  },
  EXPIRED: {
    label: 'Đã hết hạn',
    message: 'Đơn hàng đã hết thời gian giữ chỗ.',
    tone: 'error'
  },
  FAILED: {
    label: 'Thất bại',
    message: 'Xử lý đơn hàng thất bại.',
    tone: 'error'
  }
};

@Component({
  selector: 'app-order-payment-panel',
  standalone: true,
  imports: [CommonModule, CountdownTimerComponent],
  template: `
    <div class="space-y-6 text-left">
      <!-- Order Status Log -->
      <div class="bg-[#F5F6F8] rounded-xl p-5 border border-[#E1E5EE]">
        <div class="flex items-center justify-between gap-3 mb-4 pb-3 border-b border-dashed border-[#D0D7E3]">
          <div>
            <h3 class="font-display text-sm font-bold text-[#121622]">Nhật ký trạng thái đơn hàng</h3>
            <p class="text-xs text-[#5A6275] mt-0.5">
              Trạng thái hiện tại:
              <span class="font-bold text-[#121622]">{{ getStatusLabel(order().status) }}</span>
              ({{ order().status }})
            </p>
          </div>
          @if (order().status === 'PENDING') {
            <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold bg-[#FEF3C7] text-[#92400E] border border-[#FDE68A] tabular-nums">
              <span class="w-2 h-2 rounded-full bg-[#D97706] animate-ping"></span>
              Tự động tải lại sau {{ pendingReloadCountdown() }}s
            </span>
          }
        </div>

        <ol class="space-y-3">
          @for (entry of statusLogs(); track $index) {
            <li class="flex items-start gap-3 text-xs">
              <span
                class="mt-1 w-2.5 h-2.5 rounded-full shrink-0"
                [class.bg-[#1B4BFF]]="entry.tone === 'info'"
                [class.bg-[#D97706]]="entry.tone === 'warning'"
                [class.bg-[#0D9488]]="entry.tone === 'success'"
                [class.bg-[#E11D48]]="entry.tone === 'error'"></span>
              <div class="flex-1 min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="font-bold text-[#121622]">{{ entry.status }}</span>
                  <span class="text-[#7C8498] tabular-nums">{{ formatTime(entry.timestamp) }}</span>
                </div>
                <p class="text-[#5A6275] mt-0.5 leading-relaxed">{{ entry.message }}</p>
              </div>
            </li>
          }
        </ol>
      </div>

      <!-- Payment Success Banner -->
      @if (paymentSuccessBanner()) {
        <div class="p-4 sm:p-5 rounded-xl bg-[#F0FDFA] border border-[#99F6E4] text-[#115E59] flex items-start gap-3">
          <svg class="w-5 h-5 text-[#0D9488] shrink-0 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M5 13l4 4L19 7" />
          </svg>
          <div>
            <span class="font-bold text-sm block">Thanh toán thành công!</span>
            <span class="text-xs leading-relaxed">{{ paymentSuccessBanner() }}</span>
          </div>
        </div>
      }

      <!-- Payment Section for RESERVED orders -->
      @if (order().status === 'RESERVED') {
        <div class="rounded-xl border border-[#C7D7FE] bg-[#F8FAFF] p-5 sm:p-6 space-y-5">
          @if (!transaction()) {
            <div>
              <h3 class="font-display text-base font-bold text-[#121622]">Chọn phương thức thanh toán</h3>
              <p class="text-xs text-[#5A6275] mt-1">Chọn cổng thanh toán bên dưới và nhấn "Thanh toán ngay" để khởi tạo giao dịch.</p>
            </div>

            @if (loadingProviders()) {
              <p class="text-xs text-[#5A6275]">Đang tải phương thức thanh toán...</p>
            } @else if (providers().length === 0) {
              <p class="text-xs text-[#DC2626] font-semibold">Hiện chưa có phương thức thanh toán khả dụng.</p>
            } @else {
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                @for (p of providers(); track p.id) {
                  <button
                    type="button"
                    (click)="selectedProviderId.set(p.id)"
                    class="p-3.5 rounded-xl border text-left transition-all flex items-center justify-between gap-3"
                    [class.border-[#1B4BFF]]="selectedProviderId() === p.id"
                    [class.bg-white]="selectedProviderId() === p.id"
                    [class.ring-2]="selectedProviderId() === p.id"
                    [class.ring-[#1B4BFF]/20]="selectedProviderId() === p.id"
                    [class.border-[#E1E5EE]]="selectedProviderId() !== p.id"
                    [class.bg-white/70]="selectedProviderId() !== p.id">
                    <div>
                      <span class="font-bold text-sm text-[#121622] block">{{ p.name }}</span>
                      <span class="text-xs text-[#5A6275] uppercase">{{ p.code }}</span>
                    </div>
                    <span
                      class="w-4 h-4 rounded-full border-2 flex items-center justify-center shrink-0"
                      [class.border-[#1B4BFF]]="selectedProviderId() === p.id"
                      [class.border-[#C7CEDE]]="selectedProviderId() !== p.id">
                      @if (selectedProviderId() === p.id) {
                        <span class="w-2 h-2 rounded-full bg-[#1B4BFF]"></span>
                      }
                    </span>
                  </button>
                }
              </div>
            }

            @if (paymentError()) {
              <p class="text-xs font-semibold text-[#DC2626]">{{ paymentError() }}</p>
            }

            <div class="flex justify-end">
              <button
                type="button"
                (click)="createTransaction()"
                [disabled]="creatingTx() || !selectedProviderId()"
                class="w-full sm:w-auto px-6 py-3 rounded-xl text-sm font-semibold bg-[#1B4BFF] text-white hover:bg-[#143AD6] disabled:opacity-50 disabled:cursor-not-allowed transition-colors">
                {{ creatingTx() ? 'Đang tạo giao dịch...' : 'Thanh toán ngay' }}
              </button>
            </div>
          } @else {
            <!-- Transaction Payment Info -->
            <div class="space-y-5">
              <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b border-dashed border-[#C7D7FE]">
                <div>
                  <span class="text-xs font-semibold text-[#1B4BFF] block">Thông tin thanh toán</span>
                  <h3 class="font-display text-lg font-bold text-[#121622]">
                    {{ formatCurrency(transaction()!.amount) }}
                  </h3>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <span
                    class="px-3 py-1 rounded-lg text-xs font-semibold border"
                    [class.bg-[#FEF3C7]]="transaction()!.status === 'NOT_STARTED' || transaction()!.status === 'EXECUTING'"
                    [class.text-[#92400E]]="transaction()!.status === 'NOT_STARTED' || transaction()!.status === 'EXECUTING'"
                    [class.border-[#FDE68A]]="transaction()!.status === 'NOT_STARTED' || transaction()!.status === 'EXECUTING'"
                    [class.bg-[#F0FDFA]]="transaction()!.status === 'SUCCESS'"
                    [class.text-[#115E59]]="transaction()!.status === 'SUCCESS'"
                    [class.border-[#99F6E4]]="transaction()!.status === 'SUCCESS'"
                    [class.bg-[#FFF1F2]]="transaction()!.status === 'FAILED'"
                    [class.text-[#9F1239]]="transaction()!.status === 'FAILED'"
                    [class.border-[#FECDD3]]="transaction()!.status === 'FAILED'">
                    {{ transaction()!.status }}
                  </span>
                  @if (transaction()!.expired_at && transaction()!.status !== 'SUCCESS') {
                    <app-countdown-timer [expiresAt]="transaction()!.expired_at" />
                  }
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-12 gap-5 items-center">
                @if (transaction()!.checkout_url) {
                  <div class="sm:col-span-5 flex flex-col items-center bg-white rounded-xl p-4 border border-[#E1E5EE]">
                    <img
                      [src]="transaction()!.checkout_url"
                      alt="Mã QR thanh toán"
                      class="w-48 h-48 object-contain rounded-lg" />
                    <a
                      [href]="transaction()!.checkout_url"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="mt-3 text-xs font-semibold text-[#1B4BFF] hover:underline">
                      Mở ảnh / liên kết thanh toán
                    </a>
                  </div>
                }

                <div [class]="transaction()!.checkout_url ? 'sm:col-span-7 space-y-3 text-xs' : 'sm:col-span-12 space-y-3 text-xs'">
                  <div class="bg-white rounded-xl p-3.5 border border-[#E1E5EE] flex items-center justify-between gap-2">
                    <div>
                      <span class="text-[#5A6275] block">Mã giao dịch</span>
                      <span class="font-mono font-semibold text-[#121622] break-all">{{ transaction()!.id }}</span>
                    </div>
                  </div>

                  @if (transaction()!.payment_code) {
                    <div class="bg-white rounded-xl p-3.5 border border-[#E1E5EE] flex items-center justify-between gap-2">
                      <div>
                        <span class="text-[#5A6275] block">Nội dung chuyển khoản (Payment Code)</span>
                        <span class="font-mono font-bold text-sm text-[#1B4BFF]">{{ transaction()!.payment_code }}</span>
                      </div>
                      <button
                        type="button"
                        (click)="copyText(transaction()!.payment_code!)"
                        class="px-3 py-1.5 rounded-lg text-xs font-semibold bg-[#F5F6F8] hover:bg-[#E1E5EE] text-[#121622] transition-colors shrink-0">
                        {{ copied() ? 'Đã chép' : 'Sao chép' }}
                      </button>
                    </div>
                  }

                  @if (transaction()!.status !== 'SUCCESS' && transaction()!.status !== 'FAILED') {
                    <div class="p-3 rounded-xl bg-white/80 border border-[#E1E5EE] text-[#5A6275] flex items-center gap-2.5">
                      <span class="w-2.5 h-2.5 rounded-full bg-[#1B4BFF] animate-pulse shrink-0"></span>
                      <span>
                        Hệ thống đang tự động kiểm tra trạng thái thanh toán mỗi 6 giây
                        @if (sseConnected()) {
                          và lắng nghe thông báo tức thì từ cổng thanh toán.
                        }
                      </span>
                    </div>
                  }
                </div>
              </div>
            </div>
          }
        </div>
      }
    </div>
  `
})
export class OrderPaymentPanelComponent implements OnInit {
  readonly order = input.required<OrderResponse>();
  readonly orderUpdated = output<OrderResponse>();

  private readonly orderApi = inject(OrderApiService);
  private readonly paymentApi = inject(PaymentApiService);
  private readonly destroyRef = inject(DestroyRef);

  readonly statusLogs = signal<OrderStatusLogEntry[]>([]);
  readonly providers = signal<PaymentProviderResponse[]>([]);
  readonly loadingProviders = signal<boolean>(false);
  readonly selectedProviderId = signal<string>('');
  readonly transaction = signal<PaymentTransactionResponse | null>(null);
  readonly creatingTx = signal<boolean>(false);
  readonly paymentError = signal<string | null>(null);
  readonly paymentSuccessBanner = signal<string | null>(null);
  readonly sseConnected = signal<boolean>(false);
  readonly copied = signal<boolean>(false);
  readonly pendingReloadCountdown = signal<number>(5);

  private lastLoggedOrderStatus = '';
  private existingTxCheckedForOrderId = '';
  private orderPollSub: Subscription | null = null;
  private pendingCountdownTimer: ReturnType<typeof setInterval> | null = null;
  private txPollSub: Subscription | null = null;
  private sseSub: Subscription | null = null;

  constructor() {
    effect(() => {
      const currentOrder = this.order();
      if (!currentOrder) return;

      if (currentOrder.status !== this.lastLoggedOrderStatus) {
        this.lastLoggedOrderStatus = currentOrder.status;
        const meta = ORDER_STATUS_META[currentOrder.status] ?? {
          label: currentOrder.status,
          message: `Trạng thái đơn hàng chuyển sang ${currentOrder.status}.`,
          tone: 'info' as const
        };
        this.appendLog(currentOrder.status, meta.message, meta.tone);
      }

      if (currentOrder.status === 'PENDING') {
        this.startOrderPolling(currentOrder.id);
      } else {
        this.stopOrderPolling();
      }

      if (currentOrder.status === 'RESERVED' && this.existingTxCheckedForOrderId !== currentOrder.id) {
        this.existingTxCheckedForOrderId = currentOrder.id;
        this.restoreExistingTransaction(currentOrder.id);
      }

      if (currentOrder.status === 'PAID' || currentOrder.status === 'CONFIRMED') {
        this.stopPaymentTracking();
        if (!this.paymentSuccessBanner()) {
          this.paymentSuccessBanner.set('Đơn hàng đã được thanh toán và xác nhận.');
        }
      }
    });

    this.destroyRef.onDestroy(() => {
      this.stopOrderPolling();
      this.stopPaymentTracking();
    });
  }

  ngOnInit(): void {
    this.loadProviders();
  }

  private loadProviders(): void {
    this.loadingProviders.set(true);
    this.paymentApi
      .listActiveProviders()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (res) => {
          this.loadingProviders.set(false);
          const list = res.data || [];
          this.providers.set(list);
          if (list.length > 0 && !this.selectedProviderId()) {
            this.selectedProviderId.set(list[0].id);
          }
        },
        error: () => {
          this.loadingProviders.set(false);
        }
      });
  }

  private restoreExistingTransaction(orderId: string): void {
    this.paymentApi
      .getPaymentByOrderId(orderId)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (res) => {
          if (res.data) {
            this.handleTransactionLoaded(res.data, 'Đã khôi phục thông tin giao dịch thanh toán hiện tại.');
          }
        },
        error: () => {
          // No transaction created yet for this order — user can choose provider and pay.
        }
      });
  }

  createTransaction(): void {
    const currentOrder = this.order();
    const providerId = this.selectedProviderId();
    if (!currentOrder || currentOrder.status !== 'RESERVED' || !providerId || this.creatingTx()) {
      return;
    }

    this.creatingTx.set(true);
    this.paymentError.set(null);

    const idempotencyKey =
      typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
        ? crypto.randomUUID()
        : `${currentOrder.id}-${Date.now()}`;

    this.paymentApi
      .createPaymentTransaction({
        order_id: currentOrder.id,
        provider_id: providerId,
        amount: currentOrder.total_amount,
        currency: currentOrder.currency || 'VND',
        idempotency_key: idempotencyKey
      })
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (res) => {
          this.creatingTx.set(false);
          if (res.data) {
            this.handleTransactionLoaded(
              res.data,
              `Đã tạo giao dịch thanh toán (${res.data.payment_code || res.data.id}). Vui lòng hoàn tất thanh toán.`
            );
          }
        },
        error: (err) => {
          this.creatingTx.set(false);
          this.paymentError.set(err?.message || 'Không thể khởi tạo giao dịch thanh toán.');
        }
      });
  }

  private handleTransactionLoaded(tx: PaymentTransactionResponse, logMessage: string): void {
    this.transaction.set(tx);
    this.appendLog(`PAYMENT_${tx.status}`, logMessage, tx.status === 'SUCCESS' ? 'success' : 'info');

    if (tx.status === 'SUCCESS') {
      this.onPaymentSucceeded(tx.reference_code);
      return;
    }
    if (tx.status === 'FAILED') {
      this.stopPaymentTracking();
      this.appendLog('PAYMENT_FAILED', 'Giao dịch thanh toán thất bại.', 'error');
      return;
    }

    this.startPaymentTracking(tx);
  }

  private startOrderPolling(orderId: string): void {
    if (this.orderPollSub) return;
    this.pendingReloadCountdown.set(5);
    this.pendingCountdownTimer = setInterval(() => {
      const next = this.pendingReloadCountdown() - 1;
      this.pendingReloadCountdown.set(next <= 0 ? 5 : next);
    }, 1000);

    this.orderPollSub = interval(5000)
      .pipe(
        switchMap(() => {
          this.pendingReloadCountdown.set(5);
          return this.orderApi.getOrderById(orderId).pipe(catchError(() => EMPTY));
        })
      )
      .subscribe((res) => {
        if (res.data) {
          this.orderUpdated.emit(res.data);
          if (res.data.status !== 'PENDING') {
            this.stopOrderPolling();
          }
        }
      });
  }

  private stopOrderPolling(): void {
    if (this.pendingCountdownTimer) {
      clearInterval(this.pendingCountdownTimer);
      this.pendingCountdownTimer = null;
    }
    if (this.orderPollSub) {
      this.orderPollSub.unsubscribe();
      this.orderPollSub = null;
    }
  }

  private startPaymentTracking(tx: PaymentTransactionResponse): void {
    this.startTransactionPolling(tx.id);
    this.startSSEStream(tx.order_id);
  }

  private startTransactionPolling(txId: string): void {
    if (this.txPollSub) return;
    // Poll every 6 seconds (within the requested 5-10s interval)
    this.txPollSub = interval(6000)
      .pipe(
        switchMap(() =>
          this.paymentApi.getPaymentById(txId).pipe(catchError(() => EMPTY))
        )
      )
      .subscribe((res) => {
        if (!res.data) return;
        const latest = res.data;
        const prevStatus = this.transaction()?.status;
        this.transaction.set(latest);

        if (latest.status !== prevStatus) {
          if (latest.status === 'SUCCESS') {
            this.onPaymentSucceeded(latest.reference_code);
          } else if (latest.status === 'FAILED') {
            this.stopPaymentTracking();
            this.appendLog('PAYMENT_FAILED', 'Giao dịch thanh toán thất bại hoặc đã hết hạn.', 'error');
          } else {
            this.appendLog(`PAYMENT_${latest.status}`, `Trạng thái giao dịch: ${latest.status}`, 'info');
          }
        }
      });
  }

  private startSSEStream(orderId: string): void {
    if (this.sseSub) return;
    this.sseConnected.set(true);
    this.sseSub = this.paymentApi.streamOrderPaymentEvents(orderId).subscribe({
      next: (evt: PaymentStatusEvent) => {
        if (evt.status === 'SUCCESS') {
          const current = this.transaction();
          if (current) {
            this.transaction.set({
              ...current,
              status: 'SUCCESS',
              reference_code: evt.reference_code || current.reference_code,
              paid_amount: evt.paid_amount ?? current.paid_amount,
              paid_at: evt.paid_at ?? current.paid_at
            });
          }
          this.onPaymentSucceeded(evt.reference_code, true);
        } else if (evt.status === 'FAILED') {
          const current = this.transaction();
          if (current) {
            this.transaction.set({ ...current, status: 'FAILED' });
          }
          this.stopPaymentTracking();
          this.appendLog('PAYMENT_FAILED', 'Nhận thông báo thanh toán thất bại.', 'error');
        }
      },
      error: () => {
        // SSE failed/disconnected; polling continues automatically as fallback.
        this.sseConnected.set(false);
        this.sseSub = null;
      },
      complete: () => {
        this.sseConnected.set(false);
        this.sseSub = null;
      }
    });
  }

  private onPaymentSucceeded(referenceCode?: string, viaWebhook = false): void {
    this.stopPaymentTracking();
    const sourceText = viaWebhook ? 'qua thông báo realtime từ webhook' : 'khi kiểm tra trạng thái';
    const refText = referenceCode ? ` (Mã tham chiếu: ${referenceCode})` : '';
    this.paymentSuccessBanner.set(`Giao dịch đã hoàn tất ${sourceText}${refText}.`);
    this.appendLog('PAYMENT_SUCCESS', `Thanh toán thành công ${sourceText}${refText}.`, 'success');

    // Refresh order so status transitions to PAID on the UI
    this.orderApi
      .getOrderById(this.order().id)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (res) => {
          if (res.data) {
            this.orderUpdated.emit(res.data);
          }
        }
      });
  }

  private stopPaymentTracking(): void {
    if (this.txPollSub) {
      this.txPollSub.unsubscribe();
      this.txPollSub = null;
    }
    if (this.sseSub) {
      this.sseSub.unsubscribe();
      this.sseSub = null;
    }
    this.sseConnected.set(false);
  }

  private appendLog(status: string, message: string, tone: OrderStatusLogEntry['tone']): void {
    const entry: OrderStatusLogEntry = {
      timestamp: new Date().toISOString(),
      status,
      message,
      tone
    };
    this.statusLogs.update((logs) => [...logs, entry]);
  }

  getStatusLabel(status: string): string {
    return ORDER_STATUS_META[status]?.label || status;
  }

  copyText(text: string): void {
    if (typeof navigator !== 'undefined' && navigator.clipboard) {
      navigator.clipboard.writeText(text).then(() => {
        this.copied.set(true);
        setTimeout(() => this.copied.set(false), 2000);
      });
    }
  }

  formatTime(iso: string): string {
    return new Date(iso).toLocaleTimeString('vi-VN', {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit'
    });
  }

  formatCurrency(amount: number): string {
    return new Intl.NumberFormat('vi-VN', { style: 'currency', currency: 'VND' }).format(amount);
  }
}
