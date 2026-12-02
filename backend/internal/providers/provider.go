package providers

import "context"

type Status string

const (
	StatusPending Status = "PENDING"
	StatusSuccess Status = "SUCCESSFUL"
	StatusFailed  Status = "FAILED"
)

type CollectRequest struct {
	Amount      int64
	Phone       string
	Description string
	Reference   string
}

type CollectResult struct {
	ProviderRef string
	Status      Status
}

type PaymentProvider interface {
	Collect(ctx context.Context, req CollectRequest) (CollectResult, error)
	Status(ctx context.Context, providerRef string) (Status, error)
}