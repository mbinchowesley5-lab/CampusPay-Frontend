package mtn

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Mock imitates MTN for local development when you have no MTN account yet.
// A request stays PENDING for a few seconds, then succeeds, unless the phone ends in 0 (then it fails).
type Mock struct {
	Delay time.Duration
	mu    sync.Mutex
	reqs  map[string]mockReq
}

type mockReq struct {
	phone string
	at    time.Time
	amt   int64
}

func NewMock() *Mock { return &Mock{Delay: 5 * time.Second, reqs: map[string]mockReq{}} }

func (m *Mock) RequestToPay(_ context.Context, r RequestToPay) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reqs[r.ReferenceID] = mockReq{phone: r.Phone, at: time.Now(), amt: r.Amount}
	return nil
}

func (m *Mock) Status(_ context.Context, id string) (PaymentStatus, error) {
	m.mu.Lock()
	r, ok := m.reqs[id]
	m.mu.Unlock()
	if !ok {
		return PaymentStatus{}, &APIError{StatusCode: http.StatusNotFound, Body: "mock: unknown reference"}
	}
	if time.Since(r.at) < m.Delay {
		return PaymentStatus{Status: "PENDING"}, nil
	}
	if strings.HasSuffix(r.phone, "0") {
		return PaymentStatus{Status: "FAILED", Reason: "PAYER_REJECTED"}, nil
	}
	return PaymentStatus{Status: "SUCCESSFUL", FinancialTransactionID: "MOCK-" + strings.ToUpper(id[:8])}, nil
}
