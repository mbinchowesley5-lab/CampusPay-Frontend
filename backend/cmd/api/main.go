package main

import (
	"log"
	"net/http"
	"os"

	"github.com/andon-samuel/campuspay/backend/internal/payments"
	"github.com/andon-samuel/campuspay/backend/internal/platform/httpx"
	"github.com/andon-samuel/campuspay/backend/internal/providers"
	"github.com/andon-samuel/campuspay/backend/internal/providers/campay"
	"github.com/andon-samuel/campuspay/backend/internal/providers/fake"
)

func main() {
	var provider providers.PaymentProvider = fake.New()
	if os.Getenv("PAYMENT_PROVIDER") == "campay" {
		provider = campay.New(os.Getenv("CAMPAY_BASE_URL"),
			os.Getenv("CAMPAY_USER"), os.Getenv("CAMPAY_PASS"))
	}

	pay := payments.NewHandler(provider)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", httpx.Health)
	mux.HandleFunc("POST /payments", pay.Create)
	mux.HandleFunc("GET /payments/{id}", pay.Get)
	mux.HandleFunc("POST /webhooks/momo", pay.Webhook)

	log.Println("CampusPay API running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}