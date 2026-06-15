#!/usr/bin/env bash
set -euo pipefail

echo "🧩 One-time GCP setup (OIDC/WIF, no JSON keys)"

echo "Activate : \n- Cloud function API\n- Cloud Build API\n- Cloud Run Admin API\n- IAM Service Account Credentials API"

# Prerequisites
# - docker installed
# - gcloud configured (gcloud auth login)
# - fill this variable :
PROJECT_ID=md-tasks-progress-badge
REPO=""
OWNER=""

function gcloud() {
  docker run --rm -v $HOME/.config/gcloud:/root/.config/gcloud google/cloud-sdk:572.0.0-slim gcloud "$@"
}

POOL_ID=github
PROVIDER_ID=github-oidc

# Create project only if it doesn't exist
gcloud projects list --filter="projectId=${PROJECT_ID}" --format="value(projectId)" | grep -q "^${PROJECT_ID}$" || \
  gcloud projects create "$PROJECT_ID"

gcloud config set project "$PROJECT_ID"

Create deployer service account:
gcloud iam service-accounts create github-deployer \
  --display-name "GitHub deployer for markdown-progress"

PROJECT_NUMBER=$(gcloud projects describe "$PROJECT_ID" --format='value(projectNumber)')
SA="github-deployer@${PROJECT_ID}.iam.gserviceaccount.com"

echo "Project ID: $PROJECT_ID"
echo "Project Number: $PROJECT_NUMBER"
echo "Service Account: $SA"

Grant deploy permissions on project:
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:${SA}" \
  --role="roles/cloudfunctions.developer"

gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:${SA}" \
  --role="roles/run.admin"

gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:${SA}" \
  --role="roles/artifactregistry.writer"

gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:${SA}" \
  --role="roles/cloudbuild.builds.editor"

gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:${SA}" \
  --role="roles/iam.serviceAccountUser"

gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:${SA}" \
  --role="roles/storage.admin"

exit


# Create Workload Identity Pool + Provider
gcloud iam workload-identity-pools create "$POOL_ID" \
  --project="$PROJECT_ID" \
  --location="global" \
  --display-name="GitHub Actions Pool"

gcloud iam workload-identity-pools providers create-oidc "$PROVIDER_ID" \
  --project="$PROJECT_ID" \
  --location="global" \
  --workload-identity-pool="$POOL_ID" \
  --display-name="GitHub Actions Provider" \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-condition="assertion.repository_owner=='${OWNER}'" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.ref=assertion.ref"

# Allow only your repo to use the service account
gcloud iam service-accounts add-iam-policy-binding "$SA" \
  --role="roles/iam.workloadIdentityUser" \
  --member="principalSet://iam.googleapis.com/projects/${PROJECT_NUMBER}/locations/global/workloadIdentityPools/${POOL_ID}/attribute.repository/${OWNER}/${REPO}"

# Workload Identity Provider (full name)
echo "Workload Identity Provider: "
gcloud iam workload-identity-pools providers describe github-oidc \
  --project=md-tasks-progress-badge \
  --location=global \
  --workload-identity-pool=github \
  --format="value(name)"

# Service account email
echo "service account:"
echo "github-deployer@${PROJECT_ID}.iam.gserviceaccount.com"

gcloud billing accounts list
echo "Copy account ID and run \ngcloud billing projects link $PROJECT_ID --billing-account=XXX"
