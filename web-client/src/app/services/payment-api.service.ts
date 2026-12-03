import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';
import { API_CONFIG } from '../core/config/api.config';
import { ApiResponse } from '../core/models/api-response.model';
import { AuthService } from '../core/services/auth.service';
import {
  CreatePaymentTransactionRequest,
  PaymentProviderResponse,
  PaymentStatusEvent,
  PaymentTransactionResponse
} from '../core/models/payment.model';

@Injectable({
  providedIn: 'root'
})
export class PaymentApiService {
  private readonly http = inject(HttpClient);
  private readonly authService = inject(AuthService);
  private readonly paymentsUrl = `${API_CONFIG.baseUrl}/payments`;
  private readonly providersUrl = `${API_CONFIG.baseUrl}/payment-providers`;

  listActiveProviders(): Observable<ApiResponse<PaymentProviderResponse[]>> {
    return this.http.get<ApiResponse<PaymentProviderResponse[]>>(`${this.providersUrl}/active`);
  }

  createPaymentTransaction(req: CreatePaymentTransactionRequest): Observable<ApiResponse<PaymentTransactionResponse>> {
    const headers = new HttpHeaders({
      'Idempotency-Key': req.idempotency_key
    });
    return this.http.post<ApiResponse<PaymentTransactionResponse>>(this.paymentsUrl, req, { headers });
  }

  getPaymentById(id: string): Observable<ApiResponse<PaymentTransactionResponse>> {
    return this.http.get<ApiResponse<PaymentTransactionResponse>>(`${this.paymentsUrl}/${id}`);
  }

  getPaymentByOrderId(orderId: string): Observable<ApiResponse<PaymentTransactionResponse>> {
    return this.http.get<ApiResponse<PaymentTransactionResponse>>(`${this.paymentsUrl}/order/${orderId}`);
  }

  /**
   * Opens an authenticated SSE stream for realtime payment status updates for an order.
   */
  streamOrderPaymentEvents(orderId: string): Observable<PaymentStatusEvent> {
    return new Observable<PaymentStatusEvent>((observer) => {
      if (typeof window === 'undefined' || typeof fetch === 'undefined') {
        observer.complete();
        return;
      }

      const controller = new AbortController();
      const token = this.authService.token();
      const headers: Record<string, string> = {
        Accept: 'text/event-stream'
      };
      if (token) {
        headers['Authorization'] = `Bearer ${token}`;
      }

      (async () => {
        try {
          const response = await fetch(`${this.paymentsUrl}/order/${orderId}/events`, {
            method: 'GET',
            headers,
            signal: controller.signal
          });

          if (!response.ok || !response.body) {
            observer.error(new Error(`SSE connection failed with status ${response.status}`));
            return;
          }

          const reader = response.body.getReader();
          const decoder = new TextDecoder('utf-8');
          let buffer = '';

          while (true) {
            const { value, done } = await reader.read();
            if (done) break;

            buffer += decoder.decode(value, { stream: true });
            const blocks = buffer.split('\n\n');
            buffer = blocks.pop() ?? '';

            for (const block of blocks) {
              if (!block.trim() || block.startsWith(':')) continue;
              let eventName = 'message';
              let dataLines: string[] = [];

              for (const line of block.split('\n')) {
                if (line.startsWith('event:')) {
                  eventName = line.slice(6).trim();
                } else if (line.startsWith('data:')) {
                  dataLines.push(line.slice(5).trim());
                }
              }

              if (dataLines.length === 0) continue;
              if (eventName === 'connected') continue;

              try {
                const parsed = JSON.parse(dataLines.join('\n')) as PaymentStatusEvent;
                observer.next(parsed);
              } catch {
                // Ignore malformed non-JSON event frames
              }
            }
          }

          observer.complete();
        } catch (err: unknown) {
          if ((err as { name?: string })?.name === 'AbortError') {
            observer.complete();
            return;
          }
          observer.error(err);
        }
      })();

      return () => controller.abort();
    });
  }
}
