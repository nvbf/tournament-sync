#!/bin/bash

# Create the Firebase service account for one environment and store its key in
# Secret Manager. Safe to run again: existing accounts and secrets are kept.
# Usage: ./scripts/create-service-account.sh dev|beta|prod

set -euo pipefail

ENVIRONMENT=${1:-}
case "$ENVIRONMENT" in
  dev) PROJECT=scoreboard-sandbox-fc7ac DATABASE=development ;;
  beta | prod) PROJECT=osvb-scoreboard DATABASE=scoreboard-prod ;;
  *)
    echo "Usage: $0 dev|beta|prod" >&2
    exit 1
    ;;
esac

# Cloud Run and Secret Manager live here for all environments.
RUN_PROJECT=osvb-scoreboard
REGION=europe-west1
NAME="tournament-sync-${ENVIRONMENT}"
EMAIL="${NAME}@${PROJECT}.iam.gserviceaccount.com"
SECRET="tournament-sync-credentials-${ENVIRONMENT}"

# The account the backend runs as needs to read the secret.
RUNTIME_ACCOUNT=$(gcloud run services describe "$NAME" --project="$RUN_PROJECT" --region="$REGION" \
  --format="value(spec.template.spec.serviceAccountName)")
if [[ -z "$RUNTIME_ACCOUNT" ]]; then
  echo "Error: could not find the runtime service account of $NAME" >&2
  exit 1
fi

if gcloud iam service-accounts describe "$EMAIL" --project="$PROJECT" >/dev/null 2>&1; then
  echo "Service account $EMAIL already exists"
else
  gcloud iam service-accounts create "$NAME" --project="$PROJECT" --display-name="$NAME Firebase access"
  sleep 10 # new accounts are not visible to IAM right away
fi

# Firestore access is limited to this environment's database.
gcloud projects add-iam-policy-binding "$PROJECT" --member="serviceAccount:$EMAIL" --role=roles/datastore.user \
  --condition="expression=resource.name==\"projects/$PROJECT/databases/$DATABASE\",title=$DATABASE-only" >/dev/null
# Users are shared by the whole project, so this cannot be limited further.
gcloud projects add-iam-policy-binding "$PROJECT" --member="serviceAccount:$EMAIL" --role=roles/firebaseauth.admin \
  --condition=None >/dev/null

if gcloud secrets describe "$SECRET" --project="$RUN_PROJECT" >/dev/null 2>&1; then
  echo "Secret $SECRET already exists, no new key created"
else
  KEY_DIR=$(mktemp -d)
  trap 'rm -rf "$KEY_DIR"' EXIT
  gcloud iam service-accounts keys create "$KEY_DIR/key.json" --project="$PROJECT" --iam-account="$EMAIL"
  gcloud secrets create "$SECRET" --project="$RUN_PROJECT" --data-file="$KEY_DIR/key.json"
fi

gcloud secrets add-iam-policy-binding "$SECRET" --project="$RUN_PROJECT" \
  --member="serviceAccount:$RUNTIME_ACCOUNT" --role=roles/secretmanager.secretAccessor >/dev/null

echo "Done: $NAME uses $EMAIL, with its key in $SECRET"
