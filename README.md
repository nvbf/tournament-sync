# Tournament sync

## Cloud Run and Cloud Build pipelines

Cloud Build pipeline files and setup instructions are in:

- cloudbuild/main-build.yaml
- cloudbuild/dev-deploy.yaml
- cloudbuild/release-dispatch.yaml
- cloudbuild/beta-deploy.yaml
- cloudbuild/prod-deploy.yaml
- cloudbuild/SETUP.md

Bootstrap script:

- setup.sh

## User roles

Accounts are `user`, `admin` or `owner`. The role is stored as a custom claim in
Firebase Auth. Dev has its own users (`scoreboard-sandbox-fc7ac`). Beta and prod
share users (`osvb-scoreboard`), so a role in one applies in the other.

- Owners can give and remove any role.
- Admins can only add and remove admins.
- Nobody can change their own role.

Appoint the first owner after they have created an account in the app:

```bash
task set-role EMAIL=someone@example.com ROLE=owner  # add ENV=prod for beta and prod
```

The service account in `FIRESTORE_CREDENTIAL_JSON` needs the
`roles/firebaseauth.admin` role to list users and change roles.
`scripts/create-service-account.sh` sets this up, see cloudbuild/SETUP.md.
