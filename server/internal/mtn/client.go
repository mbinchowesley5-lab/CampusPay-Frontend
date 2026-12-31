// Package mtn talks to the MTN MoMo Collections API (request-to-pay).
package mtn

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"campuspay/server/internal/config"
)

// RequestToPay is what we ask MTN to collect from the student's wallet.
type RequestToPay struct {
	ReferenceID  string // X-Reference-Id (UUID v4); also used to look the payment up later
	Phone        string // normalized MSISDN
	Amount       int64
	ExternalID   string
	PayerMessage string
	PayeeNote    string
	CallbackURL  string // optional, must be https
}

// PaymentStatus is MTN's answer for one reference id.
type PaymentStatus struct {
	Status                 string // PENDING | SUCCESSFUL | FAILED
	FinancialTransactionID string
	Reason                 string
	Amount                 string
	Currency               string
}

// Collector is the part of MTN the service needs. The real Client and the local Mock both satisfy it.
type Collector interface {
	RequestToPay(ctx context.Context, r RequestToPay) error
	Status(ctx context.Context, referenceID string) (PaymentStatus, error)
}

// APIError is a non-2xx answer from MTN.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("mtn api error: status %d: %s", e.StatusCode, e.Body)
}

// Definitive reports whether MTN clearly refused the request (4xx), as opposed to a
// timeout or 5xx where the request may or may not have been accepted.
func (e *APIError) Definitive() bool { return e.StatusCode >= 400 && e.StatusCode < 500 }

type Client struct {
	cfg  config.MTN
	http *http.Client

	mu     sync.Mutex
	token  string
	expiry time.Time
}

func NewClient(cfg config.MTN) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 25 * time.Second}}
}

// accessToken returns a cached bearer token, renewing it a minute before it expires (3600s lifetime).
func (c *Client) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.expiry) {
		return c.token, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/collection/token/", nil)
	if err != nil {
		return "", err
	}
	basic := base64.StdEncoding.EncodeToString([]byte(c.cfg.APIUser + ":" + c.cfg.APIKey))
	req.Header.Set("Authorization", "Basic "+basic)
	req.Header.Set("Ocp-Apim-Subscription-Key", c.cfg.SubscriptionKey)
	body, status, err := c.do(req)
	if err != nil {
		return "", err
	}
	if status/100 != 2 {
		return "", &APIError{StatusCode: status, Body: truncate(string(body))}
	}
	var tr struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tr); err != nil || tr.AccessToken == "" {
		return "", fmt.Errorf("mtn token: unexpected response")
	}
	if tr.ExpiresIn <= 0 {
		tr.ExpiresIn = 3600
	}
	c.token = tr.AccessToken
	c.expiry = time.Now().Add(time.Duration(tr.ExpiresIn-60) * time.Second)
	return c.token, nil
}

func (c *Client) do(req *http.Request) ([]byte, int, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return b, resp.StatusCode, err
}

func (c *Client) authed(ctx context.Context, method, path string, body []byte, ref string) (*http.Request, error) {
	tok, err := c.accessToken(ctx)
	if err != nil {
		return nil, err
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.cfg.BaseURL+path, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("X-Target-Environment", c.cfg.TargetEnv)
	req.Header.Set("Ocp-Apim-Subscription-Key", c.cfg.SubscriptionKey)
	if ref != "" {
		req.Header.Set("X-Reference-Id", ref)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func (c *Client) RequestToPay(ctx context.Context, r RequestToPay) error {
	payload, _ := json.Marshal(map[string]any{
		"amount":       strconv.FormatInt(r.Amount, 10),
		"currency":     c.cfg.Currency,
		"externalId":   r.ExternalID,
		"payer":        map[string]string{"partyIdType": "MSISDN", "partyId": r.Phone},
		"payerMessage": r.PayerMessage,
		"payeeNote":    r.PayeeNote,
	})
	req, err := c.authed(ctx, http.MethodPost, "/collection/v1_0/requesttopay", payload, r.ReferenceID)
	if err != nil {
		return err
	}
	if r.CallbackURL != "" {
		req.Header.Set("X-Callback-Url", r.CallbackURL)
	}
	body, status, err := c.do(req)
	if err != nil {
		return err
	}
	if status != http.StatusAccepted && status/100 != 2 {
		if status == http.StatusUnauthorized {
			c.invalidateToken()
		}
		return &APIError{StatusCode: status, Body: truncate(string(body))}
	}
	return nil
}

func (c *Client) invalidateToken() {
	c.mu.Lock()
	c.token = ""
	c.mu.Unlock()
}

func (c *Client) Status(ctx context.Context, referenceID string) (PaymentStatus, error) {
	req, err := c.authed(ctx, http.MethodGet, "/collection/v1_0/requesttopay/"+url.PathEscape(referenceID), nil, "")
	if err != nil {
		return PaymentStatus{}, err
	}
	body, status, err := c.do(req)
	if err != nil {
		return PaymentStatus{}, err
	}
	if status/100 != 2 {
		if status == http.StatusUnauthorized {
			c.invalidateToken()
		}
		return PaymentStatus{}, &APIError{StatusCode: status, Body: truncate(string(body))}
	}
	var raw struct {
		Status                 string          `json:"status"`
		FinancialTransactionID string          `json:"financialTransactionId"`
		Amount                 string          `json:"amount"`
		Currency               string          `json:"currency"`
		Reason                 json.RawMessage `json:"reason"` // string or {code,message} depending on API version
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return PaymentStatus{}, fmt.Errorf("mtn status: unexpected response")
	}
	return PaymentStatus{
		Status:                 raw.Status,
		FinancialTransactionID: raw.FinancialTransactionID,
		Reason:                 reasonText(raw.Reason),
		Amount:                 raw.Amount,
		Currency:               raw.Currency,
	}, nil
}

func reasonText(r json.RawMessage) string {
	if len(r) == 0 || string(r) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(r, &s) == nil {
		return s
	}
	var o struct{ Code, Message string }
	if json.Unmarshal(r, &o) == nil {
		if o.Message != "" {
			return o.Code + ": " + o.Message
		}
		return o.Code
	}
	return ""
}

func truncate(s string) string {
	if len(s) > 300 {
		return s[:300]
	}
	return s
}
