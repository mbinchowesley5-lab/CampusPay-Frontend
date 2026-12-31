// Package payments holds the business rules: validate, store, ask MTN, and keep the stored status in sync.
package payments

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"

	"campuspay/server/internal/fees"
	"campuspay/server/internal/model"
	"campuspay/server/internal/mtn"
	"campuspay/server/internal/ratelimit"
	"campuspay/server/internal/storage"
)

// UserError is a problem the caller can fix; Code is the HTTP status to answer with.
type UserError struct {
	Code int
	Msg  string
}

func (e *UserError) Error() string { return e.Msg }

func bad(msg string) error { return &UserError{Code: 400, Msg: msg} }

type Service struct {
	Store         storage.Store
	MTN           mtn.Collector
	Fees          *fees.Catalog
	Currency      string // sent to MTN
	Sandbox       bool
	PublicBaseURL string
	Limiter       *ratelimit.Limiter
	Log           *slog.Logger
	Now           func() time.Time
}

type InitiateInput struct {
	StudentName string
	Email       string
	PhoneNumber string
	FeeIDs      []string
	AmountXAF   *int64 // optional; if present it must equal the server-side total
	ClientIP    string
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // the OS random source failing is unrecoverable
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func maskPhone(p string) string {
	if len(p) <= 4 {
		return "***"
	}
	return strings.Repeat("*", len(p)-3) + p[len(p)-3:]
}

func (s *Service) Initiate(ctx context.Context, in InitiateInput) (*model.Transaction, error) {
	name := strings.TrimSpace(in.StudentName)
	if len(name) < 2 || len(name) > 100 {
		return nil, bad("student name is required (2-100 characters)")
	}
	email := strings.TrimSpace(in.Email)
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email || len(email) > 254 {
		return nil, bad("a valid email address is required")
	}
	if len(in.FeeIDs) == 0 || len(in.FeeIDs) > 20 {
		return nil, bad("choose at least one fee")
	}
	total, err := s.Fees.Total(in.FeeIDs)
	if err != nil {
		return nil, bad(err.Error())
	}
	if in.AmountXAF != nil && *in.AmountXAF != total {
		return nil, bad("the amount does not match the selected fees")
	}
	var phone string
	if s.Sandbox {
		phone, err = mtn.NormalizeSandbox(in.PhoneNumber)
	} else {
		phone, err = mtn.NormalizeCameroon(in.PhoneNumber)
	}
	if err != nil {
		return nil, bad(err.Error())
	}

	// Anyone can call this endpoint, and every call pops up a prompt on somebody's phone.
	if !s.Limiter.Allow("ip:"+in.ClientIP, 10, time.Minute) || !s.Limiter.Allow("phone:"+phone, 3, 10*time.Minute) {
		return nil, &UserError{Code: 429, Msg: "too many payment attempts, please wait a few minutes"}
	}

	now := s.Now().UTC()
	t := &model.Transaction{
		ReferenceID: newUUID(), StudentName: name, Email: email, FeeIDs: in.FeeIDs,
		PhoneNumber: phone, AmountXAF: total, Status: model.StatusPending,
		Currency: s.Currency, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.Store.Create(ctx, t); err != nil {
		return nil, err
	}

	cb := ""
	if strings.HasPrefix(s.PublicBaseURL, "https://") { // MTN only calls back to public https URLs
		cb = s.PublicBaseURL + "/api/payments/webhook"
	}
	err = s.MTN.RequestToPay(ctx, mtn.RequestToPay{
		ReferenceID: t.ReferenceID, Phone: phone, Amount: total, ExternalID: t.ReferenceID,
		PayerMessage: "CampusPay school fees", PayeeNote: "Ref " + t.ReferenceID[:8], CallbackURL: cb,
	})
	if err != nil {
		var ae *mtn.APIError
		if errors.As(err, &ae) && ae.Definitive() {
			// MTN clearly said no: nothing can ever be charged for this reference.
			s.Log.Error("mtn rejected request", "ref", t.ReferenceID, "status", ae.StatusCode, "body", ae.Body)
			s.Store.Settle(ctx, t.ReferenceID, model.StatusFailed, "", "MTN rejected the request")
			return nil, &UserError{Code: 502, Msg: "MTN MoMo could not start the payment, please try again later"}
		}
		// Timeout or 5xx: MTN may have accepted it. Keep it PENDING; the status check asks MTN for the truth,
		// so we never mark FAILED a payment the student might still approve.
		s.Log.Warn("mtn request outcome unknown, keeping PENDING", "ref", t.ReferenceID, "err", err)
	}
	s.Log.Info("payment initiated", "ref", t.ReferenceID, "phone", maskPhone(phone), "amount", total)
	return t, nil
}

// Status returns the stored transaction, asking MTN first if it is still PENDING.
func (s *Service) Status(ctx context.Context, referenceID string) (*model.Transaction, error) {
	if !uuidRe.MatchString(referenceID) {
		return nil, &UserError{Code: 404, Msg: "payment not found"}
	}
	t, err := s.Store.Get(ctx, referenceID)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, &UserError{Code: 404, Msg: "payment not found"}
	}
	if err != nil {
		return nil, err
	}
	return s.refresh(ctx, t)
}

// Callback handles MTN's webhook. The body is NEVER trusted for the outcome: it only tells us
// which payment changed, and we then ask MTN directly.
func (s *Service) Callback(ctx context.Context, externalID string) error {
	if !uuidRe.MatchString(externalID) {
		return bad("unknown payment")
	}
	t, err := s.Store.Get(ctx, externalID)
	if errors.Is(err, storage.ErrNotFound) {
		return nil // not ours; acknowledge so MTN stops retrying
	}
	if err != nil {
		return err
	}
	_, err = s.refresh(ctx, t)
	return err
}

func (s *Service) refresh(ctx context.Context, t *model.Transaction) (*model.Transaction, error) {
	if t.Status != model.StatusPending {
		return t, nil
	}
	st, err := s.MTN.Status(ctx, t.ReferenceID)
	if err != nil {
		var ae *mtn.APIError
		if errors.As(err, &ae) && ae.StatusCode == 404 && s.Now().Sub(t.CreatedAt) > 2*time.Minute {
			return s.Store.Settle(ctx, t.ReferenceID, model.StatusFailed, "", "payment request not found at MTN")
		}
		s.Log.Warn("mtn status check failed", "ref", t.ReferenceID, "err", err)
		return t, nil // still pending as far as we know
	}
	switch strings.ToUpper(st.Status) {
	case "SUCCESSFUL":
		if !s.matches(t, st) {
			s.Log.Error("MTN reported a different amount/currency; not marking successful", "ref", t.ReferenceID, "amount", st.Amount, "currency", st.Currency)
			return t, nil
		}
		return s.Store.Settle(ctx, t.ReferenceID, model.StatusSuccessful, st.FinancialTransactionID, "")
	case "FAILED":
		return s.Store.Settle(ctx, t.ReferenceID, model.StatusFailed, st.FinancialTransactionID, st.Reason)
	}
	return t, nil
}

func (s *Service) matches(t *model.Transaction, st mtn.PaymentStatus) bool {
	if st.Currency != "" && !strings.EqualFold(st.Currency, t.Currency) {
		return false
	}
	if st.Amount != "" {
		f, err := strconv.ParseFloat(st.Amount, 64)
		if err != nil || int64(f) != t.AmountXAF {
			return false
		}
	}
	return true
}
