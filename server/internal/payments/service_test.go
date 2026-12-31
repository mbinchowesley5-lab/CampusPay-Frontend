package payments

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"campuspay/server/internal/config"
	"campuspay/server/internal/fees"
	"campuspay/server/internal/mtn"
	"campuspay/server/internal/ratelimit"
	"campuspay/server/internal/storage"
)

// fakeMTN behaves like the MTN Collections API.
type fakeMTN struct {
	mu        sync.Mutex
	state     map[string]string // ref -> PENDING|SUCCESSFUL|FAILED
	bodies    map[string]map[string]any
	headers   map[string]http.Header
	tokenHits int
	rejectAll bool
}

func (f *fakeMTN) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case r.URL.Path == "/collection/token/":
		f.tokenHits++
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Basic ") {
			w.WriteHeader(401)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "token_type": "access_token", "expires_in": 3600})
	case r.URL.Path == "/collection/v1_0/requesttopay" && r.Method == "POST":
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		if f.rejectAll {
			w.WriteHeader(400)
			w.Write([]byte(`{"code":"BAD"}`))
			return
		}
		ref := r.Header.Get("X-Reference-Id")
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		f.bodies[ref], f.headers[ref] = b, r.Header.Clone()
		f.state[ref] = "PENDING"
		w.WriteHeader(202)
	case strings.HasPrefix(r.URL.Path, "/collection/v1_0/requesttopay/"):
		ref := strings.TrimPrefix(r.URL.Path, "/collection/v1_0/requesttopay/")
		st, ok := f.state[ref]
		if !ok {
			w.WriteHeader(404)
			return
		}
		out := map[string]any{"status": st, "amount": f.bodies[ref]["amount"], "currency": f.bodies[ref]["currency"], "externalId": ref}
		switch st {
		case "SUCCESSFUL":
			out["financialTransactionId"] = "FT-777"
		case "FAILED":
			out["reason"] = map[string]string{"code": "PAYER_REJECTED", "message": "payer said no"}
		}
		json.NewEncoder(w).Encode(out)
	default:
		w.WriteHeader(404)
	}
}

type env struct {
	srv   *httptest.Server
	fake  *fakeMTN
	store storage.Store
	api   http.Handler
	svc   *Service
}

func setup(t *testing.T, sandbox bool, publicBase string) *env {
	fake := &fakeMTN{state: map[string]string{}, bodies: map[string]map[string]any{}, headers: map[string]http.Header{}}
	ts := httptest.NewServer(fake)
	t.Cleanup(ts.Close)
	store, err := storage.NewLocal(filepath.Join(t.TempDir(), "t.json"))
	if err != nil {
		t.Fatal(err)
	}
	cat, _ := fees.Load("")
	cur, target := "EUR", "sandbox"
	if !sandbox {
		cur, target = "XAF", "mtncameroon"
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := &Service{
		Store: store, Fees: cat, Currency: cur, Sandbox: sandbox, PublicBaseURL: publicBase,
		MTN:     mtn.NewClient(config.MTN{BaseURL: ts.URL, TargetEnv: target, Currency: cur, SubscriptionKey: "sub", APIUser: "u", APIKey: "k"}),
		Limiter: ratelimit.New(), Log: log, Now: time.Now,
	}
	mux := http.NewServeMux()
	(&Handler{Svc: svc, Log: log}).Register(mux)
	return &env{srv: ts, fake: fake, store: store, api: mux, svc: svc}
}

func (e *env) call(method, path, body string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	e.api.ServeHTTP(rec, req)
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

const goodBody = `{"studentName":"Daniel Etoa","email":"parent@example.com","phoneNumber":"%s","feeIds":["tuition","lab"],"amountXAF":145000}`

func body(phone string) string { return strings.Replace(goodBody, "%s", phone, 1) }

func TestHappyPathLive(t *testing.T) {
	e := setup(t, false, "https://api.example.com")
	code, out := e.call("POST", "/api/payments/initiate", body("670 00 00 01"))
	if code != 201 || out["status"] != "PENDING" {
		t.Fatalf("initiate: %d %v", code, out)
	}
	ref := out["referenceId"].(string)
	if _, leaked := out["phoneNumber"]; leaked {
		t.Fatal("response must not leak the phone number")
	}

	// what MTN received
	b, h := e.fake.bodies[ref], e.fake.headers[ref]
	if b["amount"] != "145000" || b["currency"] != "XAF" || b["externalId"] != ref {
		t.Fatalf("bad MTN body: %v", b)
	}
	if b["payer"].(map[string]any)["partyId"] != "237670000001" || b["payer"].(map[string]any)["partyIdType"] != "MSISDN" {
		t.Fatalf("bad payer: %v", b["payer"])
	}
	if h.Get("X-Target-Environment") != "mtncameroon" || h.Get("X-Callback-Url") != "https://api.example.com/api/payments/webhook" || h.Get("Ocp-Apim-Subscription-Key") != "sub" {
		t.Fatalf("bad MTN headers: %v", h)
	}

	// still pending
	if _, out = e.call("GET", "/api/payments/status/"+ref, ""); out["status"] != "PENDING" {
		t.Fatalf("want PENDING: %v", out)
	}
	// student approves -> next poll syncs the store
	e.fake.mu.Lock()
	e.fake.state[ref] = "SUCCESSFUL"
	e.fake.mu.Unlock()
	_, out = e.call("GET", "/api/payments/status/"+ref, "")
	if out["status"] != "SUCCESSFUL" || out["financialTransactionId"] != "FT-777" {
		t.Fatalf("want SUCCESSFUL+FT-777: %v", out)
	}
	stored, _ := e.store.Get(nil, ref)
	if stored.Status != "SUCCESSFUL" || stored.FinancialTransactionID != "FT-777" || stored.StudentName != "Daniel Etoa" || stored.PhoneNumber != "237670000001" {
		t.Fatalf("stored record wrong: %+v", stored)
	}
	if e.fake.tokenHits != 1 {
		t.Fatalf("token should be cached, fetched %d times", e.fake.tokenHits)
	}
}

func TestFailedPayment(t *testing.T) {
	e := setup(t, false, "")
	_, out := e.call("POST", "/api/payments/initiate", body("680000002"))
	ref := out["referenceId"].(string)
	if _, ok := e.fake.headers[ref]["X-Callback-Url"]; ok {
		t.Fatal("no callback header when PUBLIC_BASE_URL is not https")
	}
	e.fake.state[ref] = "FAILED"
	_, out = e.call("GET", "/api/payments/status/"+ref, "")
	if out["status"] != "FAILED" || !strings.Contains(out["reason"].(string), "PAYER_REJECTED") {
		t.Fatalf("want FAILED with reason: %v", out)
	}
}

func TestWebhookUsesMTNNotTheBody(t *testing.T) {
	e := setup(t, false, "")
	_, out := e.call("POST", "/api/payments/initiate", body("670000003"))
	ref := out["referenceId"].(string)

	// attacker claims success, but MTN says PENDING: nothing may change
	for _, m := range []string{"PUT", "POST"} {
		code, _ := e.call(m, "/api/payments/webhook", `{"externalId":"`+ref+`","status":"SUCCESSFUL","financialTransactionId":"EVIL"}`)
		if code != 200 {
			t.Fatalf("%s webhook: %d", m, code)
		}
	}
	if s, _ := e.store.Get(nil, ref); s.Status != "PENDING" || s.FinancialTransactionID != "" {
		t.Fatalf("forged webhook changed the record: %+v", s)
	}
	// MTN really succeeded -> webhook settles it with MTN's data
	e.fake.state[ref] = "SUCCESSFUL"
	e.call("PUT", "/api/payments/webhook", `{"externalId":"`+ref+`"}`)
	if s, _ := e.store.Get(nil, ref); s.Status != "SUCCESSFUL" || s.FinancialTransactionID != "FT-777" {
		t.Fatalf("webhook did not settle: %+v", s)
	}
	if code, _ := e.call("POST", "/api/payments/webhook", `not json`); code != 400 {
		t.Fatalf("garbage webhook: %d", code)
	}
	if code, _ := e.call("POST", "/api/payments/webhook", `{"externalId":"11111111-1111-4111-8111-111111111111"}`); code != 200 {
		t.Fatalf("unknown payment webhook should be acknowledged: %d", code)
	}
}

func TestValidation(t *testing.T) {
	e := setup(t, false, "")
	cases := map[string]string{
		"bad phone":       `{"studentName":"Dan","email":"a@b.cd","phoneNumber":"691234567","feeIds":["lab"]}`,
		"orange number":   `{"studentName":"Dan","email":"a@b.cd","phoneNumber":"655123456","feeIds":["lab"]}`,
		"tampered amount": `{"studentName":"Dan","email":"a@b.cd","phoneNumber":"670000001","feeIds":["tuition"],"amountXAF":1}`,
		"unknown fee":     `{"studentName":"Dan","email":"a@b.cd","phoneNumber":"670000001","feeIds":["free-money"]}`,
		"duplicate fee":   `{"studentName":"Dan","email":"a@b.cd","phoneNumber":"670000001","feeIds":["lab","lab"]}`,
		"no fees":         `{"studentName":"Dan","email":"a@b.cd","phoneNumber":"670000001","feeIds":[]}`,
		"bad email":       `{"studentName":"Dan","email":"nope","phoneNumber":"670000001","feeIds":["lab"]}`,
		"no name":         `{"studentName":" ","email":"a@b.cd","phoneNumber":"670000001","feeIds":["lab"]}`,
		"not json":        `hello`,
	}
	for name, b := range cases {
		if code, out := e.call("POST", "/api/payments/initiate", b); code != 400 {
			t.Errorf("%s: want 400, got %d %v", name, code, out)
		}
	}
	if len(e.fake.state) != 0 {
		t.Fatal("no invalid request may reach MTN")
	}
	// amount omitted -> server total is used
	_, out := e.call("POST", "/api/payments/initiate", `{"studentName":"Dan","email":"a@b.cd","phoneNumber":"670000001","feeIds":["sports"]}`)
	if out["amountXAF"] != float64(15000) {
		t.Fatalf("server-side price expected: %v", out)
	}
}

func TestSandboxAcceptsMTNTestNumbers(t *testing.T) {
	e := setup(t, true, "")
	code, out := e.call("POST", "/api/payments/initiate", body("46733123450"))
	if code != 201 {
		t.Fatalf("%d %v", code, out)
	}
	ref := out["referenceId"].(string)
	if e.fake.bodies[ref]["currency"] != "EUR" || e.fake.headers[ref].Get("X-Target-Environment") != "sandbox" {
		t.Fatal("sandbox must use EUR / sandbox")
	}
}

func TestRateLimit(t *testing.T) {
	e := setup(t, false, "")
	for i := 0; i < 3; i++ {
		if code, _ := e.call("POST", "/api/payments/initiate", body("670000009")); code != 201 {
			t.Fatalf("attempt %d: %d", i, code)
		}
	}
	if code, _ := e.call("POST", "/api/payments/initiate", body("670000009")); code != 429 {
		t.Fatalf("4th attempt for the same phone should be 429, got %d", code)
	}
}

func TestMTNRejectionMarksFailed(t *testing.T) {
	e := setup(t, false, "")
	e.fake.rejectAll = true
	code, _ := e.call("POST", "/api/payments/initiate", body("670000004"))
	if code != 502 {
		t.Fatalf("want 502, got %d", code)
	}
}

func TestMTNOutageKeepsPending(t *testing.T) {
	e := setup(t, false, "")
	e.srv.Close() // MTN unreachable: we cannot know if the student will get a prompt
	code, out := e.call("POST", "/api/payments/initiate", body("670000005"))
	if code != 201 || out["status"] != "PENDING" {
		t.Fatalf("outcome unknown must stay PENDING (never FAILED), got %d %v", code, out)
	}
	if s, _ := e.store.Get(nil, out["referenceId"].(string)); s.Status != "PENDING" {
		t.Fatalf("stored status %s", s.Status)
	}
}

func TestStatusEdgeCases(t *testing.T) {
	e := setup(t, false, "")
	if code, _ := e.call("GET", "/api/payments/status/not-a-uuid", ""); code != 404 {
		t.Fatalf("bad id: %d", code)
	}
	if code, _ := e.call("GET", "/api/payments/status/11111111-1111-4111-8111-111111111111", ""); code != 404 {
		t.Fatalf("unknown id: %d", code)
	}
}

func TestVanishedAtMTNEventuallyFails(t *testing.T) {
	e := setup(t, false, "")
	_, out := e.call("POST", "/api/payments/initiate", body("670000006"))
	ref := out["referenceId"].(string)
	delete(e.fake.state, ref) // MTN has no record of it
	if _, out = e.call("GET", "/api/payments/status/"+ref, ""); out["status"] != "PENDING" {
		t.Fatalf("young payment must stay PENDING: %v", out)
	}
	e.svc.Now = func() time.Time { return time.Now().Add(3 * time.Minute) }
	if _, out = e.call("GET", "/api/payments/status/"+ref, ""); out["status"] != "FAILED" {
		t.Fatalf("old unknown payment should fail: %v", out)
	}
}
