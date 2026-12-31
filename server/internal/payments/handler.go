package payments

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"campuspay/server/internal/model"
)

type Handler struct {
	Svc *Service
	Log *slog.Logger
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/payments/initiate", h.initiate)
	mux.HandleFunc("GET /api/payments/status/{referenceId}", h.status)
	mux.HandleFunc("PUT /api/payments/webhook", h.webhook)
	mux.HandleFunc("POST /api/payments/webhook", h.webhook)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	var ue *UserError
	if errors.As(err, &ue) {
		writeJSON(w, ue.Code, map[string]string{"error": ue.Msg})
		return
	}
	h.Log.Error("internal error", "err", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong, please try again"})
}

// clientIP uses the right-most X-Forwarded-For entry (the one Google's front end appended;
// anything to its left can be forged by the caller).
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// publicView is all the app is allowed to see: no phone number, no email.
type publicView struct {
	ReferenceID            string       `json:"referenceId"`
	Status                 model.Status `json:"status"`
	AmountXAF              int64        `json:"amountXAF"`
	FinancialTransactionID string       `json:"financialTransactionId"`
	Reason                 string       `json:"reason,omitempty"`
	CreatedAt              time.Time    `json:"createdAt"`
}

func view(t *model.Transaction) publicView {
	return publicView{t.ReferenceID, t.Status, t.AmountXAF, t.FinancialTransactionID, t.Reason, t.CreatedAt}
}

func (h *Handler) initiate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var body struct {
		StudentName string   `json:"studentName"`
		Email       string   `json:"email"`
		PhoneNumber string   `json:"phoneNumber"`
		FeeIDs      []string `json:"feeIds"`
		AmountXAF   *int64   `json:"amountXAF"`
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&body); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request body"})
		return
	}
	t, err := h.Svc.Initiate(r.Context(), InitiateInput{
		StudentName: body.StudentName, Email: body.Email, PhoneNumber: body.PhoneNumber,
		FeeIDs: body.FeeIDs, AmountXAF: body.AmountXAF, ClientIP: clientIP(r),
	})
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, view(t))
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	t, err := h.Svc.Status(r.Context(), r.PathValue("referenceId"))
	if err != nil {
		h.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, view(t))
}

func (h *Handler) webhook(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var body struct {
		ExternalID string `json:"externalId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := h.Svc.Callback(r.Context(), body.ExternalID); err != nil {
		var ue *UserError
		if errors.As(err, &ue) {
			w.WriteHeader(ue.Code)
			return
		}
		h.Log.Error("webhook failed", "err", err)
		w.WriteHeader(http.StatusInternalServerError) // lets MTN retry
		return
	}
	w.WriteHeader(http.StatusOK)
}
