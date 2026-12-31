// Command provision creates a SANDBOX API user and API key for MTN MoMo Collections.
// Run once:  go run ./cmd/provision
// It prints the MTN_API_USER and MTN_API_KEY lines to paste into .env.
// (Live/production credentials come from MTN's partner portal, not from this tool.)
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"campuspay/server/internal/config"
)

func uuid() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func main() {
	config.LoadDotEnv(".env")
	key := os.Getenv("MTN_SUBSCRIPTION_KEY")
	base := os.Getenv("MTN_BASE_URL")
	if base == "" {
		base = "https://sandbox.momodeveloper.mtn.com"
	}
	if key == "" {
		fmt.Println("Set MTN_SUBSCRIPTION_KEY in .env first (the Collections primary key from momodeveloper.mtn.com > Profile > Subscriptions).")
		os.Exit(1)
	}
	if base != "https://sandbox.momodeveloper.mtn.com" {
		fmt.Println("This tool only creates sandbox users. Refusing to run against", base)
		os.Exit(1)
	}
	callbackHost := "localhost"
	if pb := os.Getenv("PUBLIC_BASE_URL"); pb != "" {
		if u, err := url.Parse(pb); err == nil && u.Host != "" {
			callbackHost = u.Host
		}
	}
	client := &http.Client{Timeout: 25 * time.Second}
	user := uuid()

	body, _ := json.Marshal(map[string]string{"providerCallbackHost": callbackHost})
	req, _ := http.NewRequest("POST", base+"/v1_0/apiuser", bytes.NewReader(body))
	req.Header.Set("X-Reference-Id", user)
	req.Header.Set("Ocp-Apim-Subscription-Key", key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("request failed:", err)
		os.Exit(1)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 201 {
		fmt.Println("could not create API user:", resp.StatusCode, string(b))
		os.Exit(1)
	}

	req, _ = http.NewRequest("POST", base+"/v1_0/apiuser/"+user+"/apikey", nil)
	req.Header.Set("Ocp-Apim-Subscription-Key", key)
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println("request failed:", err)
		os.Exit(1)
	}
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	var out struct {
		APIKey string `json:"apiKey"`
	}
	if resp.StatusCode/100 != 2 || json.Unmarshal(b, &out) != nil || out.APIKey == "" {
		fmt.Println("could not create API key:", resp.StatusCode, string(b))
		os.Exit(1)
	}
	fmt.Println("Add these two lines to server/.env:")
	fmt.Println()
	fmt.Println("MTN_API_USER=" + user)
	fmt.Println("MTN_API_KEY=" + out.APIKey)
}
