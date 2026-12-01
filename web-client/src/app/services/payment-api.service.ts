import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';
import { API_CONFIG } from '../core/config/api.config';
import { ApiResponse } from '../core/models/api-response.model';
import {
  CreatePaymentTransactionRequest,
  PaymentProviderResponse,
  PaymentTransactionResponse
} from '../core/models/payment.model';

@Injectable({
  providedIn: 'root'
})
export class PaymentApiService {
  private readonly http = inject(HttpClient);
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

  getPaymentByOrderId(orderId: string): Observable<ApiResponse<PaymentTransactionResponse>> {
    return this.http.get<ApiResponse<PaymentTransactionResponse>>(`${this.paymentsUrl}/order/${orderId}`);
  }
}
