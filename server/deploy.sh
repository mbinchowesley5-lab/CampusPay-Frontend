#!/usr/bin/env bash
# Deploys the CampusPay server to Google Cloud Run. Run from the server/ folder,
# ideally in Google Cloud Shell (https://shell.cloud.google.com) where gcloud is already installed.
set -euo pipefail

PROJECT_ID="${PROJECT_ID:?set PROJECT_ID, e.g. export PROJECT_ID=my-school-project}"
REGION="${REGION:-europe-west1}"
SERVICE="${SERVICE:-campuspay-api}"
MTN_API_USER="${MTN_API_USER:?set MTN_API_USER}"
MTN_TARGET_ENV="${MTN_TARGET_ENV:-mtncameroon}"   # use "sandbox" to test the deployment without real money
MTN_CURRENCY="${MTN_CURRENCY:-XAF}"               # use "EUR" with sandbox

gcloud config set project "$PROJECT_ID"
gcloud services enable run.googleapis.com cloudbuild.googleapis.com firestore.googleapis.com \
  secretmanager.googleapis.com artifactregistry.googleapis.com

# One-time: Firestore database (Native mode)
gcloud firestore databases describe >/dev/null 2>&1 || \
  gcloud firestore databases create --location="$REGION" --type=firestore-native

# One-time: service account the server runs as (can read/write Firestore, nothing else)
SA="campuspay-api@${PROJECT_ID}.iam.gserviceaccount.com"
gcloud iam service-accounts describe "$SA" >/dev/null 2>&1 || \
  gcloud iam service-accounts create campuspay-api --display-name="CampusPay API"
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$SA" --role="roles/datastore.user" --condition=None >/dev/null

# One-time: secrets (you will be asked to paste each value)
for NAME in mtn-subscription-key mtn-api-key; do
  gcloud secrets describe "$NAME" >/dev/null 2>&1 || {
    read -rsp "Paste value for secret $NAME: " VAL; echo
    printf %s "$VAL" | gcloud secrets create "$NAME" --data-file=-
  }
  gcloud secrets add-iam-policy-binding "$NAME" \
    --member="serviceAccount:$SA" --role="roles/secretmanager.secretAccessor" >/dev/null
done

# Cloud Run URLs are predictable, so we can set PUBLIC_BASE_URL in the very first deploy
PROJECT_NUMBER="$(gcloud projects describe "$PROJECT_ID" --format='value(projectNumber)')"
PUBLIC_URL="https://${SERVICE}-${PROJECT_NUMBER}.${REGION}.run.app"

gcloud run deploy "$SERVICE" \
  --source . \
  --region "$REGION" \
  --service-account "$SA" \
  --allow-unauthenticated \
  --max-instances 3 \
  --set-env-vars "APP_ENV=production,MTN_TARGET_ENV=${MTN_TARGET_ENV},MTN_CURRENCY=${MTN_CURRENCY},MTN_API_USER=${MTN_API_USER},PUBLIC_BASE_URL=${PUBLIC_URL},ALLOWED_ORIGINS=*" \
  --set-secrets "MTN_SUBSCRIPTION_KEY=mtn-subscription-key:latest,MTN_API_KEY=mtn-api-key:latest"

echo
echo "Deployed. Test:  curl ${PUBLIC_URL}/healthz"
echo "Put this in the app's .env:  EXPO_PUBLIC_API_URL=${PUBLIC_URL}"
