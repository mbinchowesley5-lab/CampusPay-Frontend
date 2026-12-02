package payments

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/andon-samuel/campuspay/backend/internal/providers"
)

type Payment struct {
	ID          string           `json:"id"`
	FeeID       string           `json:"fee_id"`
	Amount      int64            `json:"amount"`
	Phone       string           `json:"phone"`
	ProviderRef string           `json:"provider_ref"`
	Status      providers.Status `json:"status"`
}

type Handler struct {
	provider providers.PaymentProvider
	mu       sync.Mutex
	byID     map[string]*Payment
}

func NewHandler(p providers.PaymentProvider) *Handler {
	return &Handler{provider: p, byID: map[string]*Payment{}}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// POST /payments  (header: Idempotency-Key)
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		writeJSON(w, 400, map[string]string{"error": "Idempotency-Key header required"})
		return
	}
	var in struct {
		FeeID  string `json:"fee_id"`
		Amount int64  `json:"amount"`
		Phone  string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Amount <= 0 || in.Phone == "" {
		writeJSON(w, 400, map[string]string{"error": "invalid body"})
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if existing, ok := h.byID[key]; ok { // retry: same payment, never charge twice
		writeJSON(w, 200, existing)
		return
	}

	res, err := h.provider.Collect(r.Context(), providers.CollectRequest{
		Amount: in.Amount, Phone: in.Phone, Description: "School fees", Reference: key,
	})
	if err != nil {
		writeJSON(w, 502, map[string]string{"error": "payment provider unavailable"})
		return
	}
	p := &Payment{ID: key, FeeID: in.FeeID, Amount: in.Amount, Phone: in.Phone,
		ProviderRef: res.ProviderRef, Status: res.Status}
	h.byID[key] = p
	writeJSON(w, 202, p)
}

// GET /payments/{id}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	p, ok := h.byID[r.PathValue("id")]
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	if p.Status == providers.StatusPending {
		if st, err := h.provider.Status(r.Context(), p.ProviderRef); err == nil {
			p.Status = st
		}
	}
	writeJSON(w, 200, p)
}

// POST /webhooks/momo
// Never trust the webhook body: take the reference, then re-check with the provider.
func (h *Handler) Webhook(w http.ResponseWriter, r *http.Request) {
	ref := r.URL.Query().Get("reference")
	if ref == "" {
		var b struct {
			Reference string `json:"reference"`
		}
		json.NewDecoder(r.Body).Decode(&b)
		ref = b.Reference
	}
	st, err := h.provider.Status(r.Context(), ref)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		return
	}
	h.mu.Lock()
	for _, p := range h.byID {
		if p.ProviderRef == ref {
			p.Status = st
		}
	}
	h.mu.Unlock()
	w.WriteHeader(http.StatusOK)
}