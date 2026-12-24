# ADR: Workload Identity Federation for the Website Deploy

**Date:** 2026-12-24
**Status:** Proposed

## Context

The website deploys to Firebase Hosting (project `lars-software`, target `emeet-pixyd`) from the `deploy` job of [.github/workflows/website.yml](../../.github/workflows/website.yml), on every push to `master` that touches `website/**` or `CHANGELOG.md`, on manual `workflow_dispatch`, and after every successful `Release` run. The job runs `npx --yes firebase-tools@15.35.0 deploy --only hosting:emeet-pixyd --project lars-software` (the tool is pinned, see the bump protocol in [FIREBASE_DEPLOY_SETUP.md](../../FIREBASE_DEPLOY_SETUP.md)).

Authentication today works like this:

| Item | Value |
| ---------------------------------------------- | ---------------------------------------------------------- |
| GitHub secret | `FIREBASE_SERVICE_ACCOUNT`, the service account's JSON key |
| Service account | `github-website-deploy@lars-software.iam.gserviceaccount.com` |
| Role on the service account | `roles/firebasehosting.admin` |
| Key in use (per the setup doc, as of 2026-11-05) | `32c6a1484d9f2521f9b33dbf05b76f9ca343d2d9`, created 2026-09-19 |
| Rotation cadence | at least every 12 months (next due 2027-09-19), immediate on suspected leak |
| Who rotates | an owner of `lars-software` (e.g. `lartyhd@gmail.com`), tracked only by a calendar reminder |
| Sharing | the service account is shared across the `lars.software` sites; only this repository's key is rotated here |

In the deploy job, the `Check for deploy secret` step reads `secrets.FIREBASE_SERVICE_ACCOUNT`; every following step is conditioned on it being non-empty, so without the secret the job silently skips. The `Deploy to Firebase Hosting` step writes the JSON key to `$RUNNER_TEMP/sa.json`, exports `GOOGLE_APPLICATION_CREDENTIALS` pointing at it, and runs the pinned firebase-tools. The credentials therefore live in three places per run: the GitHub secret store, runner memory, and a file on the runner's disk for the duration of the job.

### The cost of a long-lived key

A service account JSON key is a bearer credential. Whoever holds the JSON can deploy to (and, with `roles/firebasehosting.admin`, manage) Firebase Hosting until the key is rotated or deleted; nothing checks who presents it or from where. Concretely:

- It is leakable: from a runner memory or disk snapshot, from anything that ever echoes the secret or the temp file into a log, or from the secret store itself if a repository or organization setting is ever loosened.
- It stays valid until rotated. There is no expiry binding it to a workflow, a branch, or a run.
- The rotation is manual. The setup doc sets a 12-month cadence and asks a human owner to run the `gcloud` key commands and `gh secret set`, with a calendar reminder as the only tracker. A missed reminder is invisible: the deploy keeps working while the key quietly ages.

## Options

### Option A: keep the key and the annual rotation (status quo)

No change. The credential is known good, the deploy is green, and the rotation runbook exists. The cost is permanent: one long-lived bearer credential in the repository, one manual owner task per year plus one on every suspected leak, and a blast radius that covers every deploy the key could ever make until someone notices and rotates.

### Option B: Workload Identity Federation for the deploy job (recommended)

The runner presents a short-lived OIDC token signed by GitHub. Google Cloud trusts that token only for one repository (and optionally only one branch or one workflow) through a Workload Identity Pool and a Workload Identity Provider configured in `lars-software`. The service account stays exactly as it is, but its keys are deleted: the federated identity is allowed to impersonate `github-website-deploy@lars-software` per run, and `firebase deploy` receives those short-lived credentials through Application Default Credentials instead of a key file. No long-lived secret remains anywhere; nothing to rotate for this repository.

### Option C: a second service account with narrower roles, still a key

Create a dedicated service account for this repository, grant it only the role it needs for hosting deploys, and keep the JSON-key mechanism as is. This shrinks the blast radius (the leaked key can do less) but keeps every structural cost of Option A: a long-lived bearer credential, the same manual rotation cadence, and now two service accounts to keep apart in a fleet where the setup doc already warns that the current one is shared across sites and easy to confuse with its siblings' keys.

### Comparison

| Criterion | A: key + annual rotation | B: Workload Identity Federation | C: second SA, narrower role, still a key |
| ------------------------ | ------------------------------------------------------- | --------------------------------------------------------- | ----------------------------------------- |
| Blast radius of a leak | full hosting admin on the project until someone rotates | one short-lived token, bound to one repository, minutes old | narrower than A, but still a bearer key until rotated |
| Manual work per year | one rotation (plus ad hoc on suspected leaks), owner only | none after setup: no key exists to rotate | same as A, for the new key |
| Setup effort | none (already done) | one-off: pool, provider, IAM binding, workflow change | one-off: new SA, role grant, new secret |
| Rollback time | re-create key and re-set secret, minutes | re-create key and re-set secret, revert workflow, minutes | switch the secret back to the old key, minutes |
| Risk of breaking the deploy | none (known good) | moderate at cutover (provider condition, ADC pickup, action pinning), then none | low (same mechanism, new identity) |

## Decision

Option B. Reasons:

- It removes the only long-lived credential the repository holds. The failure mode a key cannot avoid (valid until a human rotates it) becomes structurally impossible: there is no key, so nothing to leak and nothing to rotate.
- Trust is pinned to what actually deploys: one repository (`LarsArtmann/emeet-pixyd`), optionally narrowed further to `refs/heads/master` or the `website.yml` workflow. A token minted for a fork or a different job is refused.
- The deploy surface does not change: same service account, same `roles/firebasehosting.admin`, same pinned firebase-tools invocation, same post-deploy smoke tests. Only how credentials reach `firebase deploy` changes.
- Rollback is cheap and fully documented: the key mechanism can be re-created at any time while the key material does not exist (see Rollback below).

Option A is rejected because the manual rotation cost and the leak exposure recur forever. Option C is rejected as the primary path because it halves the blast radius but keeps the root cause, the long-lived key, in place.

## Migration

Steps in order. A step marked (owner step) needs the owner of `lars-software` in the Google Cloud console or with `gcloud`; the rest are ordinary repository changes.

1. (owner step) Create a Workload Identity Pool in project `lars-software`, for example id `github-pixyd`.
2. (owner step) Add a GitHub OIDC Workload Identity Provider on that pool, with an attribute mapping and an attribute condition that accepts tokens only for the repository `LarsArtmann/emeet-pixyd`, and optionally only for ref `refs/heads/master` or workflow `website.yml`. The exact claim-to-attribute mapping and the condition expression are to verify during implementation (GitHub publishes the OIDC token claims; the provider is configured against them).
3. (owner step) Grant the federated identity permission to impersonate the deploy service account: an IAM binding of `roles/iam.workloadIdentityUser` on `github-website-deploy@lars-software.iam.gserviceaccount.com`, with the member string that identifies the pool and restricts it to the repository attribute value from step 2. The exact member string is to verify during implementation. Do not delete or recreate the service account: it is shared with the other `lars.software` sites.
4. (repository change) In `.github/workflows/website.yml`, change the deploy job:
   - Add a job-level `permissions` block granting `id-token: write` (and `contents: read`, which the release-info step already needs via `github.token`). The workflow defines no `permissions` block today, so the default applies; the OIDC token is only minted when `id-token: write` is set.
   - Replace the two lines that write `$RUNNER_TEMP/sa.json` with the token exchange: exchange the job's OIDC token against the pool and provider for short-lived credentials of `github-website-deploy@lars-software`, exposed as Application Default Credentials, so the existing `npx --yes firebase-tools@15.35.0 deploy --only hosting:emeet-pixyd --project lars-software` line stays untouched. Whether this is done with a dedicated GitHub Action or with the gcloud SDK installed in the job, and the exact tool, is to verify during implementation. Whichever is used must be pinned to a commit SHA like every other action in this workflow, and `lint-workflows` (checksum-pinned actionlint plus yamllint over all workflow files) must stay green.
   - Rework the `Check for deploy secret` gate and the `secrets.FIREBASE_SERVICE_ACCOUNT != ''` condition on every deploy step. Today all deploy steps skip when the secret is empty, so removing the secret in step 6 without reworking the gate would silently disable every future deploy.
   - Update `FIREBASE_DEPLOY_SETUP.md` in the same change: its key-ID table, the annual rotation cadence, and the rotation commands become obsolete for this repository, while the bump protocol, the manual fallback, and the rollback section stay.
5. (repository change) Run the first federated deploy: `gh workflow run website.yml --repo LarsArtmann/emeet-pixyd` and watch the run. The job's own post-change live smoke tests run unchanged and are the acceptance proof: `Smoke test live site` (the live URL must serve the site, retried across CDN propagation) and `Smoke test URL shape and cache headers` (slash URL 200, slash-less 301, one `_astro/*` asset immutable, `/js/header.js` not immutable), plus the hosting release URL in the job summary.
6. (owner step) Only after step 5 is green: delete the key `32c6a1484d9f2521f9b33dbf05b76f9ca343d2d9` from `github-website-deploy@lars-software` (`gcloud iam service-accounts keys delete`, as in the setup doc), and delete the `FIREBASE_SERVICE_ACCOUNT` repository secret (`gh secret delete`). Other sites' keys on the shared service account are out of scope here and must not be touched.

## Rollback

If the first deploy after the change fails, roll back the credential mechanism:

1. (owner step) Re-create a key: `gcloud iam service-accounts keys create` for `github-website-deploy@lars-software.iam.gserviceaccount.com`, exactly as the rotation section of [FIREBASE_DEPLOY_SETUP.md](../../FIREBASE_DEPLOY_SETUP.md) does today.
2. Re-set the secret: `gh secret set FIREBASE_SERVICE_ACCOUNT --repo LarsArtmann/emeet-pixyd`.
3. Revert the workflow change (the step 4 commit), so the job writes the key file and the old `Check for deploy secret` gate works again. Deploys then run exactly as before this ADR.

This is possible at any point because the rollback key is created fresh, so step 6's deletion does not block recovery. If a bad release is already live (a content problem, not a credential problem), use the documented rollback section of the setup doc, `Rollback (bad release live)`: the Firebase console release history rollback, or `hosting:clone` with the version id, followed by the smoke check the CI deploy job uses.

## Consequences

- The repository holds no long-lived Google Cloud credential. A leaked run log or runner image contains at most an OIDC token that expires within roughly an hour (exact lifetime: to verify during implementation) and is useless outside the configured provider.
- The annual rotation reminder, the key-ID record, and the rotation commands in `FIREBASE_DEPLOY_SETUP.md` become obsolete for this repository and are removed in step 4. Nothing else tracks them today, so leaving them would invite a pointless ritual.
- The service account keeps `roles/firebasehosting.admin`, so what the deploy can do is unchanged. Whether a narrower role would still suffice for `firebase deploy --only hosting:emeet-pixyd` is to verify during implementation; narrowing it is a separate, optional hardening step after the cutover.
- One more moving part exists before the first deploy works (pool, provider, IAM binding). If the provider or the binding is wrong, the deploy fails visibly in the workflow run rather than silently, and the rollback section applies.
- What remains to verify during implementation:
  - The provider's attribute mapping: which claims the GitHub OIDC token carries (`repository`, `ref`, `workflow`) and the exact mapping and attribute-condition expressions the provider needs.
  - The exact Firebase Hosting role for a deploy-only workload (today `roles/firebasehosting.admin`), and whether a less privileged role covers the pinned deploy invocation.
  - Whether `firebase-tools` 15.35.0, the pinned version, picks up Application Default Credentials produced by the token exchange (either as `GOOGLE_APPLICATION_CREDENTIALS` or from the exchange tool's own environment), and if not, which credential-file form the exchange must produce.
  - The exact tool for the token exchange in the workflow (action or gcloud CLI) and its commit-SHA pin, such that `lint-workflows` stays green.
  - The exact lifetime and issuer of GitHub's OIDC tokens, matching the provider configuration.
