export interface PaymentProviderResponse {
  id: string;
  code: string;
  name: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreatePaymentTransactionRequest {
  order_id: string;
  provider_id: string;
  amount: number;
  currency?: string;
  idempotency_key: string;
}

export interface PaymentTransactionResponse {
  id: string;
  order_id: string;
  user_id: string;
  provider_id: string;
  amount: number;
  currency: string;
  status: 'NOT_STARTED' | 'EXECUTING' | 'SUCCESS' | 'FAILED' | string;
  payment_code?: string;
  provider_transaction_id?: string;
  checkout_url?: string;
  reference_code?: string;
  paid_amount?: number;
  paid_at?: string;
  expired_at?: string;
  idempotency_key: string;
  created_at: string;
  updated_at: string;
}

export interface PaymentStatusEvent {
  event: string;
  payment_transaction_id: string;
  order_id: string;
  user_id: string;
  status: 'NOT_STARTED' | 'EXECUTING' | 'SUCCESS' | 'FAILED' | string;
  payment_code?: string;
  reference_code?: string;
  paid_amount?: number;
  paid_at?: string;
}
