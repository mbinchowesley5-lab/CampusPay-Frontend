# CampusPay server (Go)

REST API that starts MTN MoMo payments, keeps the result in a database, and tells the app when a payment succeeded.

```
app  ──POST /api/payments/initiate──▶  server ──requesttopay──▶  MTN MoMo ──prompt──▶ student's phone
app  ◀─GET  /api/payments/status/{id}─ server ◀─status / webhook─ MTN
                                         │
                       APP_ENV=local ──▶ data/transactions.json
                       APP_ENV=production ──▶ Google Cloud Firestore
```

## 1. Run it on your laptop today (no MTN or Google account needed)

```cmd
cd server
go mod tidy
copy .env.example .env
go test ./...
go run ./cmd/server
```

`.env.example` starts in `MTN_MOCK=true` mode: MTN is simulated, a payment succeeds after about 5 seconds, and a phone number ending in `0` fails. Payments are saved in `data/transactions.json`.

Quick check (second window):

```cmd
curl http://localhost:8080/healthz
curl -X POST http://localhost:8080/api/payments/initiate -H "Content-Type: application/json" -d "{\"studentName\":\"Daniel Etoa\",\"email\":\"marie@example.com\",\"phoneNumber\":\"670000001\",\"feeIds\":[\"tuition\",\"lab\"]}"
curl http://localhost:8080/api/payments/status/PASTE_THE_referenceId_HERE
```

## 2. Test against the real MTN sandbox

1. Register at https://momodeveloper.mtn.com, subscribe to **Collections**, and copy the *primary key*.
2. In `.env`: set `MTN_MOCK=false`, `MTN_TARGET_ENV=sandbox`, `MTN_CURRENCY=EUR`, `MTN_SUBSCRIPTION_KEY=<key>`.
3. Run `go run ./cmd/provision`. It prints `MTN_API_USER` and `MTN_API_KEY`; paste both into `.env`.
4. Restart the server. In sandbox any phone number is accepted. MTN's sandbox docs list special test numbers that force failures, so check them there.

The sandbox only supports **EUR**, so the amount is sent as e.g. `145000 EUR`. That is normal for tests.

## 3. Go live (switching settings, not code)

In the production environment set:

```
APP_ENV=production
MTN_TARGET_ENV=mtncameroon
MTN_CURRENCY=XAF
```

plus your production `MTN_SUBSCRIPTION_KEY`, `MTN_API_USER`, `MTN_API_KEY` and `PUBLIC_BASE_URL`. The server refuses to start in a live environment with a currency other than XAF, or in production without `PUBLIC_BASE_URL`.

Production credentials are issued by MTN after they approve your business. They cannot be created with `cmd/provision`.

## 4. Deploy to Google Cloud Run

Easiest from **Google Cloud Shell** (https://shell.cloud.google.com), which already has `gcloud`. Upload or clone the repo, then:

```bash
cd server
go mod tidy                      # creates go.sum, needed by the Dockerfile
export PROJECT_ID=your-school-project-id
export MTN_API_USER=your-mtn-api-user
export MTN_TARGET_ENV=sandbox MTN_CURRENCY=EUR   # first deploy: test with sandbox. Remove both lines for live.
./deploy.sh
```

`deploy.sh` enables the APIs, creates the Firestore database and a least-privilege service account, stores the MTN secrets in Secret Manager, and runs this deploy command (shown so you can run it yourself):

```bash
gcloud run deploy campuspay-api \
  --source . \
  --region europe-west1 \
  --service-account campuspay-api@PROJECT_ID.iam.gserviceaccount.com \
  --allow-unauthenticated \
  --max-instances 3 \
  --set-env-vars "APP_ENV=production,MTN_TARGET_ENV=mtncameroon,MTN_CURRENCY=XAF,MTN_API_USER=YOUR_API_USER,PUBLIC_BASE_URL=https://campuspay-api-PROJECT_NUMBER.europe-west1.run.app,ALLOWED_ORIGINS=*" \
  --set-secrets "MTN_SUBSCRIPTION_KEY=mtn-subscription-key:latest,MTN_API_KEY=mtn-api-key:latest"
```

Afterwards put the printed URL in the app as `EXPO_PUBLIC_API_URL`.

To try Firestore from your laptop before deploying: `gcloud auth application-default login`, then `APP_ENV=production` with `FIRESTORE_PROJECT_ID` set (and a sandbox MTN setup).

## API

| Method | Path | Purpose |
|---|---|---|
| POST | `/api/payments/initiate` | body `{studentName, email, phoneNumber, feeIds[], amountXAF?}` → `201 {referenceId, status:"PENDING", amountXAF}` |
| GET | `/api/payments/status/{referenceId}` | `{status: PENDING\|SUCCESSFUL\|FAILED, financialTransactionId, reason}` |
| PUT/POST | `/api/payments/webhook` | MTN callback; only used as a hint, the result is always re-read from MTN |
| GET | `/healthz` | liveness |

## Security notes

- The **amount is decided by the server** from `internal/fees/default_fees.json` (or `FEES_FILE`). The app only sends fee ids; a mismatching `amountXAF` is rejected.
- Webhook bodies are never trusted: the server asks MTN for the real status.
- A payment is only moved from `PENDING` to a final state once (atomic in both stores), so a webhook and a poll cannot overwrite each other.
- If MTN times out when starting a payment, the record stays `PENDING` (never `FAILED`), because the student might still receive the prompt.
- Status responses never include the phone number or email.
- Per-IP and per-phone rate limits stop people from spamming prompts to strangers' phones (limits are per Cloud Run instance).
- Secrets live in environment variables / Secret Manager, never in git.

## Known gaps before real launch

- **No user authentication.** Anyone who can reach the API can start a payment for any fee id. Add login (e.g. Firebase Auth or JWT) and tie payments to a student record.
- The fee catalog is a static file; real balances per student should come from the school's records.
- MTN only. Orange Money and cards need separate integrations.
- Rate limiting is in-memory; use Cloud Armor or Firestore counters if you scale out.
