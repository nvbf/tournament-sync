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
Firebase Auth. Dev, beta and prod share one Firebase project, so a role applies
in all of them.

- Owners can give and remove any role.
- Admins can only add and remove admins.
- Nobody can change their own role.

Appoint the first owner after they have created an account in the app:

```bash
task set-role EMAIL=someone@example.com ROLE=owner
```

The service account in `FIRESTORE_CREDENTIAL_JSON` needs the
`roles/firebaseauth.admin` role to list users and change roles.
