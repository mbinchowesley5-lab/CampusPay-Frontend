# CampusPay mobile

JavaScript React Native frontend based on the supplied SchoolPay mobile screenshots.

## Run

Install dependencies with `npm install`, then start Expo with `npm start`. Use the Expo CLI prompt to open the Android or iOS app.

To run the app in a browser, use `npm run web` or `npx expo start --web`, then open the local URL printed by Expo (usually `http://localhost:8081`).

## Connect the app to the server

The payment flow talks to the Go server in `server/` (see `server/README.md`).

1. Start the server: `cd server`, `copy .env.example .env`, `go mod tidy`, `go run ./cmd/server` (starts in simulated-MTN mode, no accounts needed).
2. Copy `.env.example` to `.env` in the app folder and set `EXPO_PUBLIC_API_URL`:
   - Android emulator: leave it empty (uses `http://10.0.2.2:8080`).
   - Real phone on the same Wi-Fi: `http://YOUR-PC-IP:8080` (allow port 8080 in Windows Firewall).
   - Deployed: the `https://...run.app` URL from `server/deploy.sh`.
3. Restart `npm start` whenever `.env` changes.

Paying: enter an MTN MoMo number and tap **Pay now**. The app asks the server to send the MoMo prompt, then checks the status every 3 seconds until it is successful or failed. The receipt shows the real MTN transaction ID. In simulated mode a payment succeeds after about 5 seconds and a number ending in `0` fails.

## Still demo data

- Login and account creation are local UI flows; any non-empty email and password are accepted (the server needs a valid email address).
- Fees, balances and the student profile are mock data in `src/data.js`. The fee ids (`tuition`, `lab`, `sports`) and prices must match `server/internal/fees/default_fees.json`; the server decides the real amount.
- Only MTN MoMo payments are connected. Orange Money and bank card are shown as "coming soon".

## Screens

Login, create account, forgot password, Home, Payments, History, Profile, payment review/result, transaction details, and profile detail screens.
"# CampusPay-Frontend" 
