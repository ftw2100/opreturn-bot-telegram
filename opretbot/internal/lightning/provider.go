package lightning

import "context"

type Invoice struct {
  PaymentRequest string
  PaymentHash    string
  AmountSat      int64
  ExpiresAtUnix  int64
}

type Provider interface {
  CreateInvoice(ctx context.Context, sats int64, memo string) (*Invoice, error)
  CheckPayment(ctx context.Context, paymentHash string) (paid bool, err error)
}

