package campay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/andon-samuel/campuspay/backend/internal/providers"
)

type Client struct {
	baseURL string
	user    string
	pass    string
	http    *http.Client

	mu    sync.Mutex
	token string
	exp   time.Time
}

func New(baseURL, user, pass string) *Client {
	return &Client{baseURL: baseURL, user: user, pass: pass,
		http: &http.Client{Timeout: 20 * time.Second}}
}

func (c *Client) getToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && time.Now().Before(c.exp) {
		return c.token, nil
	}
	body, _ := json.Marshal(map[string]string{"username": c.user, "password": c.pass})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/token/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || out.Token == "" {
		return "", fmt.Errorf("campay auth failed (status %d)", resp.StatusCode)
	}
	c.token = out.Token
	c.exp = time.Now().Add(50 * time.Minute)
	return c.token, nil
}

func (c *Client) do(ctx context.Context, method, path string, payload any, out any) error {
	tok, err := c.getToken(ctx)
	if err != nil {
		return err
	}
	var rd *bytes.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req, _ := http.NewRequestWithContext(ctx, method, c.baseURL+path, rd)
	req.Header.Set("Authorization", "Token "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("campay error: status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) Collect(ctx context.Context, r providers.CollectRequest) (providers.CollectResult, error) {
	var out struct {
		Reference string `json:"reference"`
	}
	err := c.do(ctx, http.MethodPost, "/collect/", map[string]string{
		"amount":             strconv.FormatInt(r.Amount, 10),
		"currency":           "XAF",
		"from":               r.Phone,
		"description":        r.Description,
		"external_reference": r.Reference,
	}, &out)
	if err != nil {
		return providers.CollectResult{}, err
	}
	return providers.CollectResult{ProviderRef: out.Reference, Status: providers.StatusPending}, nil
}

func (c *Client) Status(ctx context.Context, ref string) (providers.Status, error) {
	var out struct {
		Status string `json:"status"`
	}
	if err := c.do(ctx, http.MethodGet, "/transaction/"+ref+"/", nil, &out); err != nil {
		return "", err
	}
	return providers.Status(out.Status), nil
}