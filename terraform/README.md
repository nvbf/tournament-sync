# Terraform

Minimal Google provider configuration with GCS remote state and `dev`, `beta`,
and `prod` workspaces. This scaffold does not manage existing application
resources yet. Future resources can use `local.environment` and
`local.name_prefix` for environment-specific configuration and names.

Requires Terraform >= 1.5 and < 2.0, Google Cloud CLI, and permission to create
the state bucket. Run the following commands from this directory.

## Create the state bucket once

The backend bucket must exist before `terraform init`. It is intentionally
created outside this configuration so workspace destruction cannot delete it.
Bucket names are globally unique; change `STATE_BUCKET` if this name is taken.

```bash
export PROJECT_ID=osvb-scoreboard
export STATE_BUCKET=osvb-states

gcloud auth login
gcloud auth application-default login
gcloud auth application-default set-quota-project "$PROJECT_ID"
gcloud services enable storage.googleapis.com --project="$PROJECT_ID"

gcloud storage buckets create "gs://${STATE_BUCKET}" \
  --project="$PROJECT_ID" \
  --location=europe-west1 \
  --uniform-bucket-level-access \
  --public-access-prevention

gcloud storage buckets update "gs://${STATE_BUCKET}" --versioning
```

Versioning allows recovery of overwritten state. The Terraform identity needs
`roles/storage.objectAdmin` on this bucket, plus the roles required by any
resources added later. The bucket creator normally already has access. To grant
another Terraform identity access, a bucket administrator can run:

```bash
gcloud storage buckets add-iam-policy-binding "gs://${STATE_BUCKET}" \
  --member="serviceAccount:YOUR_TERRAFORM_SA@${PROJECT_ID}.iam.gserviceaccount.com" \
  --role=roles/storage.objectAdmin
```

Use workload identity or an attached service account in CI, not downloaded keys.

## Initialize and select an environment

```bash
# Edit backend.tf if you chose a different bucket name.
terraform init
terraform workspace select -or-create dev
terraform plan
terraform apply
```

To switch environments:

```bash
terraform workspace select -or-create beta
terraform plan

terraform workspace select -or-create prod
terraform plan
```

Always review `terraform workspace show` and the plan before applying. The
`default` workspace is rejected by the configuration. No application resources
are created until resource definitions are added; currently apply only records
the environment outputs.

The GCS backend supports state locking and stores each workspace independently:

```text
gs://osvb-states/<prefix>/dev.tfstate
gs://osvb-states/<prefix>/beta.tfstate
gs://osvb-states/<prefix>/prod.tfstate
```

Workspaces separate state, not IAM permissions. Use separate configurations and
buckets with distinct identities if production requires an access boundary.
`<prefix>` is the prefix configured in `backend.tf`. The bucket can live in a
different project from application resources. Backend
settings cannot use Terraform variables or `terraform.workspace`; they are
provided at initialization. Do not switch backend buckets just to switch
workspaces. Skip bucket creation if it already exists; ensure versioning and
the required access are enabled.

## Configuration and checks

The application project and region default to `osvb-scoreboard` and
`europe-west1`. Override them with `TF_VAR_project_id`, `TF_VAR_region`, or a local
`terraform.tfvars`. Bucket settings remain in the separate `backend.tf` file.
Select an allowed workspace before validation as well as before plans and applies.

```bash
terraform fmt -check
terraform validate
```

Commit `.terraform.lock.hcl` after initialization to pin provider versions.
Local state, backend configuration, variable files, and saved `*.tfplan` plans
are ignored by Git. State and plan files can contain secrets; never commit them.