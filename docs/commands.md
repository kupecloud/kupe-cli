---
title: "Command Reference"
description: "Synopsis, flags, and examples for every kupe CLI subcommand in the v1 scope"
owner: platform-team
lastReviewed: "2026-04-20"
sidebar:
  order: 3
---

This is the v1 command reference. Every command follows the grammar in [design.md](./design.md): `kupe <noun> <verb> [NAME] [--flags]`. Every command inherits the auth/config global flags described there. Output flags are local to commands because supported formats differ by command.

Commands in this document map one-to-one to endpoints in [kupe-api/api/swagger.json](https://github.com/kupecloud/kupe-api/blob/main/api/swagger.json), plus the one self-service endpoint owned by the signup service (`kupe user delete`). Any endpoint not listed here is either in Phase 2 or intentionally not exposed via CLI.

## Coverage vs. kupe-api endpoints

| Endpoint | CLI command | Status |
|----------|-------------|--------|
| `GET /api/v1/tenants/{tenant}` | `kupe tenant get` (also `kupe auth whoami`) | v1 |
| `PATCH /api/v1/tenants/{tenant}` | — | deferred |
| `DELETE /api/v1/tenants/{tenant}` | `kupe tenant delete` | v1 |
| `GET /api/v1/tenants/{tenant}/members` | `kupe member list` | v1 |
| `POST /api/v1/tenants/{tenant}/members` | `kupe member add` | v1 |
| `PATCH /api/v1/tenants/{tenant}/members/{email}` | `kupe member update` | v1 |
| `DELETE /api/v1/tenants/{tenant}/members/{email}` | `kupe member remove` | v1 |
| `GET /api/v1/tenants/{tenant}/clusters` | `kupe cluster list` | v1 |
| `POST /api/v1/tenants/{tenant}/clusters` | `kupe cluster create` | v1 |
| `GET /api/v1/tenants/{tenant}/clusters/{name}` | `kupe cluster get` | v1 |
| `PATCH /api/v1/tenants/{tenant}/clusters/{name}` | `kupe cluster update` | v1 |
| `DELETE /api/v1/tenants/{tenant}/clusters/{name}` | `kupe cluster delete` | v1 |
| `GET /api/v1/tenants/{tenant}/clusters/{name}/kubeconfig` | `kupe cluster kubeconfig` | v1 |
| `GET /api/v1/tenants/{tenant}/clusters/{name}/access-tokens` | `kupe cluster access-tokens list` | v1 |
| `POST /api/v1/tenants/{tenant}/clusters/{name}/access-tokens` | `kupe cluster access-tokens create` | v1 |
| `GET /api/v1/tenants/{tenant}/clusters/{name}/access-tokens/{id}` | `kupe cluster access-tokens get` (also `create`, until it is issued) | v1 |
| `DELETE /api/v1/tenants/{tenant}/clusters/{name}/access-tokens/{id}` | `kupe cluster access-tokens revoke` (also `create`, for a token it could not hand over) | v1 |
| `POST /api/v1/tenants/{tenant}/clusters/{name}/access-tokens/{id}/token` | `kupe cluster access-tokens create` (collects once) | v1 |
| `GET /api/v1/tenants/{tenant}/apikeys` | `kupe apikey list` | v1 |
| `POST /api/v1/tenants/{tenant}/apikeys` | `kupe apikey create` | v1 |
| `DELETE /api/v1/tenants/{tenant}/apikeys/{id}` | `kupe apikey delete` | v1 |
| `GET /api/v1/tenants/{tenant}/run-names/{name}/availability` | `kupe run-name check` | v1 |
| `GET /api/v1/tenants/{tenant}/run-names` | `kupe run-name list` | v1 |
| `POST /api/v1/tenants/{tenant}/run-names` | `kupe run-name create` | v1 |
| `GET /api/v1/tenants/{tenant}/run-names/{name}` | `kupe run-name get` | v1 |
| `PATCH /api/v1/tenants/{tenant}/run-names/{name}` | `kupe run-name update` | v1 |
| `DELETE /api/v1/tenants/{tenant}/run-names/{name}` | `kupe run-name delete` | v1 |
| `GET /api/v1/tenants/{tenant}/secrets` | `kupe secret list` | v1 |
| `POST /api/v1/tenants/{tenant}/secrets` | `kupe secret create` | v1 |
| `GET /api/v1/tenants/{tenant}/secrets/{name}` | `kupe secret get` | v1 |
| `PATCH /api/v1/tenants/{tenant}/secrets/{name}` | `kupe secret update` | v1 |
| `DELETE /api/v1/tenants/{tenant}/secrets/{name}` | `kupe secret delete` | v1 |
| `POST /api/v1/tenants/{tenant}/secrets/{name}/refresh` | `kupe secret refresh` | v1 |
| `GET /api/v1/tenants/{tenant}/vault/{path...}` | `kupe secret values get` (metadata only) | v1 |
| `PUT /api/v1/tenants/{tenant}/vault/{path...}` | `kupe secret values set` | v1 |
| `DELETE /api/v1/tenants/{tenant}/vault/{path...}` | `kupe secret purge` | v1 |
| `GET /api/v1/tenants/{tenant}/apps` | `kupe app list` | v1 |
| `POST /api/v1/tenants/{tenant}/apps` | `kupe app create` | v1 |
| `GET /api/v1/tenants/{tenant}/apps/{app}` | `kupe app get` | v1 |
| `PATCH /api/v1/tenants/{tenant}/apps/{app}` | `kupe app update` | v1 |
| `DELETE /api/v1/tenants/{tenant}/apps/{app}` | `kupe app delete` | v1 |
| `GET /api/v1/tenants/{tenant}/apps/{app}/environments` | `kupe app env list` | v1 |
| `POST /api/v1/tenants/{tenant}/apps/{app}/environments` | `kupe app env create` | v1 |
| `GET /api/v1/tenants/{tenant}/apps/{app}/environments/{env}` | `kupe app env get` | v1 |
| `PATCH /api/v1/tenants/{tenant}/apps/{app}/environments/{env}` | `kupe app env update` | v1 |
| `DELETE /api/v1/tenants/{tenant}/apps/{app}/environments/{env}` | `kupe app env delete` | v1 |
| `PATCH /api/v1/tenants/{tenant}/apps/{app}/environments/{env}` | `kupe app deploy` | v1 |
| `POST /api/v1/tenants/{tenant}/apps/{app}/environments/{env}/retry` | `kupe app retry` | v1 |
| `GET /api/v1/tenants/{tenant}/apps/{app}/environments/{env}/releases` | `kupe app releases` (also used by `wait`) | v1 |
| `POST /api/v1/tenants/{tenant}/app-images/resolve` | `kupe app image resolve` (also used by `deploy`, `kupe job create` and `kupe job update`) | v1 |
| `POST /api/v1/tenants/{tenant}/app-deploys/without-image` | `kupe app deploy` with no `--image` (best-effort report) | v1 |
| `GET /api/v1/tenants/{tenant}/jobs` | `kupe job list` | v1 |
| `POST /api/v1/tenants/{tenant}/jobs` | `kupe job create` | v1 |
| `GET /api/v1/tenants/{tenant}/jobs/{job}` | `kupe job get`, `kupe job wait` and reads before guarded updates | v1 |
| `PATCH /api/v1/tenants/{tenant}/jobs/{job}` | `kupe job update`, `pause`, `resume`, `tag` | v1 |
| `DELETE /api/v1/tenants/{tenant}/jobs/{job}` | `kupe job delete` | v1 |
| `POST /api/v1/tenants/{tenant}/jobs/{job}/runs` | `kupe job run` | v1 |
| `GET /api/v1/tenants/{tenant}/jobs/{job}/runs` | `kupe job runs` | v1 |
| `GET /api/v1/tenants/{tenant}/jobs/{job}/runs/{run}` | `kupe job runs NAME RUN`, `kupe job run --wait` | v1 |
| `POST /api/v1/tenants/{tenant}/jobs/{job}/runs/{run}/cancel` | `kupe job cancel` | v1 |
| `GET /api/v1/tenants/{tenant}/databases` | `kupe database list` | v1 |
| `POST /api/v1/tenants/{tenant}/databases` | `kupe database create` | v1 |
| `GET /api/v1/tenants/{tenant}/databases/{name}` | `kupe database get` (also `kupe database wait`) | v1 |
| `PATCH /api/v1/tenants/{tenant}/databases/{name}` | `kupe database update`, `kupe database upgrade` (the version only) | v1 |
| `DELETE /api/v1/tenants/{tenant}/databases/{name}` | `kupe database delete` | v1 |
| `POST /api/v1/tenants/{tenant}/databases/{name}/rotate-credentials` | `kupe database rotate-credentials` | v1 |
| `GET /api/v1/tenants/{tenant}/databases/{name}/bindings` | `kupe database binding list` | v1 |
| `POST /api/v1/tenants/{tenant}/databases/{name}/bindings` | `kupe database binding add` | v1 |
| `GET /api/v1/tenants/{tenant}/databases/{name}/bindings/{binding}` | `kupe database binding get` (also `binding update`, before its `PATCH`) | v1 |
| `PATCH /api/v1/tenants/{tenant}/databases/{name}/bindings/{binding}` | `kupe database binding update` (namespaces and `--dedicated`) | v1 |
| `POST /api/v1/tenants/{tenant}/databases/{name}/bindings/{binding}/rotate-credentials` | `kupe database binding rotate-credentials` | v1 |
| `DELETE /api/v1/tenants/{tenant}/databases/{name}/bindings/{binding}` | `kupe database binding delete` | v1 |
| `GET /api/v1/tenants/{tenant}/databases/{name}/backups` | — (`kupe database backup list DATABASE` reads `GET /backups?database=` so it includes deleted databases' backups) | v1 |
| `POST /api/v1/tenants/{tenant}/databases/{name}/backups` | `kupe database backup create` | v1 |
| `GET /api/v1/tenants/{tenant}/backups` | `kupe database backup list` (also `kupe tenant delete`, for its warning) | v1 |
| `GET /api/v1/tenants/{tenant}/backups/{backup}` | `kupe database backup get` (also `backup create` while it waits, and `database create --from-backup` for the backup's storage) | v1 |
| `DELETE /api/v1/tenants/{tenant}/backups/{backup}` | `kupe database backup delete` | v1 |
| `GET /api/v1/tenants/{tenant}/registries` | `kupe registry list` | v1 |
| `POST /api/v1/tenants/{tenant}/registries` | `kupe registry create` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}` | `kupe registry get` (also `wait`, `delete`, `connect` and `logout`, which read it) | v1 |
| `PATCH /api/v1/tenants/{tenant}/registries/{name}` | `kupe registry update` | v1 |
| `DELETE /api/v1/tenants/{tenant}/registries/{name}` | `kupe registry delete` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}/bindings` | `kupe registry connection list` | v1 |
| `POST /api/v1/tenants/{tenant}/registries/{name}/bindings` | `kupe registry connect` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}/bindings/{binding}` | `kupe registry connection get` (also `connection update` before its `PATCH`, and the waits) | v1 |
| `PATCH /api/v1/tenants/{tenant}/registries/{name}/bindings/{binding}` | `kupe registry connection update` | v1 |
| `DELETE /api/v1/tenants/{tenant}/registries/{name}/bindings/{binding}` | `kupe registry disconnect` | v1 |
| `POST /api/v1/tenants/{tenant}/registries/{name}/bindings/{binding}/rotate` | `kupe registry connection rotate` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}/repositories` | `kupe registry repo list` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}/repositories/{repository}` | `kupe registry repo get` | v1 |
| `DELETE /api/v1/tenants/{tenant}/registries/{name}/repositories/{repository}` | `kupe registry repo delete` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}/repositories/{repository}/images` | `kupe registry image list` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}/repositories/{repository}/images/{reference}` | `kupe registry image get` | v1 |
| `DELETE /api/v1/tenants/{tenant}/registries/{name}/repositories/{repository}/images/{reference}` | `kupe registry image delete` | v1 |
| `DELETE /api/v1/tenants/{tenant}/registries/{name}/repositories/{repository}/tags/{tag}` | `kupe registry tag delete` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}/tokens` | `kupe registry token list` (also `logout`, for your sessions) | v1 |
| `POST /api/v1/tenants/{tenant}/registries/{name}/tokens` | `kupe registry token create` | v1 |
| `GET /api/v1/tenants/{tenant}/registries/{name}/tokens/{id}` | `kupe registry token get` (also `token create` and `login`, until it is issued) | v1 |
| `DELETE /api/v1/tenants/{tenant}/registries/{name}/tokens/{id}` | `kupe registry token revoke` (also `logout`) | v1 |
| `POST /api/v1/tenants/{tenant}/registries/{name}/sessions` | `kupe registry login` | v1 |
| `GET /api/v1/tenants/{tenant}/invoices` | `kupe invoice list` | v1 |
| `GET /api/v1/tenants/{tenant}/invoices/{name}` | `kupe invoice get` | v1 |
| `GET /api/v1/plans` | `kupe plan list` | v1 |
| `GET /api/v1/plans/{name}` | `kupe plan get` | v1 |
| `GET /api/v1/tenants/{tenant}/alertmanager/config` | — | planned (see below) |
| `GET,PUT,DELETE /api/v1/tenants/{tenant}/alertmanager/receivers[/{name}]` | — | planned (see below) |
| `GET,PUT,DELETE /api/v1/tenants/{tenant}/alertmanager/routes[/{id}]` | — | planned (see below) |
| `GET,PUT /api/v1/tenants/{tenant}/alertmanager/global` | — | planned (see below) |
| signup service `DELETE /users/me` | `kupe user delete` | v1 |

---

## `kupe version`

Print version, git commit, build date, Go runtime, and platform. Useful for support tickets.

```
$ kupe version
kupe version 0.1.0 (commit 7a3b9e4, built 2026-04-20T14:02:11Z, go1.26.3 darwin/arm64)
```

Use `kupe version --short` for just the version string.

With `-o json`:

```json
{
  "version": "0.1.0",
  "commit": "7a3b9e4",
  "buildDate": "2026-04-20T14:02:11Z",
  "goVersion": "go1.26.3",
  "platform": "darwin/arm64"
}
```

---

## `kupe completion [shell]`

Generate shell completion scripts. Output goes to stdout; user is responsible for redirecting it into the shell's completion directory.

```bash
kupe completion zsh > "${fpath[1]}/_kupe"
kupe completion bash > /etc/bash_completion.d/kupe
kupe completion fish > ~/.config/fish/completions/kupe.fish
kupe completion powershell > $PROFILE.d/kupe.ps1
```

---

## `kupe auth` — Authentication

### `kupe auth login`

Authenticate and store credentials for the current or a new context.

**Flags:**

| Flag | Description |
|------|-------------|
| `--method METHOD` | `oidc` (default device-code flow) or `token` (long-lived API key). |
| `--no-browser` | Print the sign-in link without opening a browser. No effect with `--method token`. |
| `--token TOKEN` | API key to store when `--method token` is used. Required in non-interactive token mode. |
| `--tenant NAME` | Tenant to associate with this context. Prompts if not set. |
| `--api-url URL` | Override API base URL for this context. |
| `--oidc-base-url URL` | Override the sign-in (OIDC) provider base URL. |
| `--oidc-client-id ID` | Override the OIDC public client ID. |
| `--context NAME` | Name for the context in the config file. Default: the tenant name. |
| `--no-switch` | Keep the current context and only store the new credentials. The new context still becomes current when no context is set or the current one no longer exists. |

**Examples:**

```bash
# Interactive OIDC device-code login
$ kupe auth login --tenant acme-corp
To finish signing in, open the following URL in any browser:

    https://auth.kupe.cloud/...

and enter this code:

    ABCD-EFGH

Logged in to tenant Acme Corp (acme-corp) as billy@acme.com.
Switched current context to acme-corp (was staging).

# Open the link yourself, e.g. in a private window
$ kupe auth login --tenant acme-corp --no-browser

# Scripted API-key bootstrap
$ kupe auth login --method token --tenant acme-corp --token "$KUPE_TOKEN" --context prod
```

The logged-in context becomes the current one. When that changes the current context, login prints `Switched current context to NAME (was OLD).` on stderr, leaving out `(was OLD)` when no context was current before; a re-login to the current context prints nothing extra. `--set-default` is still accepted, is hidden and has no effect.

Validates the resulting bearer token by calling `GET /api/v1/tenants/{tenant}`. Stores either the OIDC token set or API key in the OS keyring/plaintext fallback (see [auth.md](./auth.md)).

**Exit codes:** `0` on success, `3` on rejected credentials, `4` if the tenant doesn't exist.

### `kupe auth logout`

Remove credentials for a context.

**Flags:**

| Flag | Description |
|------|-------------|
| `--context NAME` | Context to log out of. Default: current. |
| `--all` | Log out of every context. |

**Examples:**

```bash
$ kupe auth logout
Logged out of "acme-corp".

$ kupe auth logout --context staging
$ kupe auth logout --all
```

Removes the token from the keyring (and from `~/.config/kupe/credentials.yaml` if the plaintext fallback was in use). Leaves the context itself in the config file — use `kupe config delete-context` to remove the full context.

### `kupe auth whoami`

Show the authenticated user, tenant, plan, context, API URL, and token storage source.

```
$ kupe auth whoami
User:    billy@acme.com
Tenant:  Acme Corp (acme-corp)
Plan:    pro
Context: acme-corp (https://api.kupe.cloud)
Storage: keyring
```

With `-o json`:

```json
{
  "user": "billy@acme.com",
  "tenant": "acme-corp",
  "tenantDisplayName": "Acme Corp",
  "plan": "pro",
  "context": "acme-corp",
  "apiUrl": "https://api.kupe.cloud",
  "storage": "keyring"
}
```

Backed by `GET /api/v1/tenants/{tenant}`. Exits `3` if the current context has no valid credentials.

### `kupe auth get-token`

Exec-plugin mode for Kubernetes. Emits a `client.authentication.k8s.io/v1` `ExecCredential` JSON to stdout. **Not intended for direct use** — called by `kubectl` when the kubeconfig was produced by `kupe cluster kubeconfig NAME` (the default exec form).

**Flags:**

| Flag | Description |
|------|-------------|
| `--context NAME` | Which context's token to return. Set automatically by the exec kubeconfig that `kupe cluster kubeconfig` produces. |

**Example output** (written to stdout, consumed by `kubectl`):

```json
{
  "apiVersion": "client.authentication.k8s.io/v1",
  "kind": "ExecCredential",
  "status": {
    "token": "kupe_abc_...",
    "expirationTimestamp": "2026-04-20T15:02:11Z"
  }
}
```

See the [Kubernetes client-go credential plugins docs](https://kubernetes.io/docs/reference/access-authn-authz/authentication/#client-go-credential-plugins) for the full contract.

---

## `kupe config` — Configuration management

Reads and writes `~/.config/kupe/config.yaml`. Token values are never printed back (redacted in `view`).

### `kupe config view`

Print the current config. Tokens are redacted (`tokenRef: keyring` shown instead).

```bash
$ kupe config view
apiVersion: kupe.cloud/v1
kind: Config
currentContext: prod
contexts:
  - name: prod
    apiUrl: https://api.kupe.cloud
    tenant: acme-corp
    tokenRef: keyring
    user: billy@acme.com
    authMethod: oidc
  - name: staging
    apiUrl: https://api.staging.kupe.cloud
    tenant: acme-staging
    tokenRef: keyring
preferences:
  output: table
  wait: true
  waitTimeout: 30m
```

Use `-o json` for machine parseability.

### `kupe config current-context`

Print the name of the current context. Pipe-friendly.

```bash
$ kupe config current-context
prod
```

### `kupe config use-context NAME`

Switch the current context.

```bash
$ kupe config use-context staging
Switched to context "staging" (tenant acme-staging).
```

### `kupe config set-context NAME`

Create or update a context. If NAME exists, merge the provided fields.

**Flags:**

| Flag | Description |
|------|-------------|
| `--api-url URL` | API base URL. |
| `--signup-url URL` | Signup service base URL used by `kupe user delete` (default `https://signup.kupe.cloud`; env `KUPE_SIGNUP_URL`). |
| `--tenant NAME` | Tenant. |
| `--token TOKEN` | Store token in keyring/plaintext fallback. |

```bash
$ kupe config set-context staging --api-url https://api.staging.kupe.cloud --tenant acme-staging
$ kupe config set-context dev --api-url api.staging.kupe.cloud --signup-url signup.staging.kupe.cloud
```

### `kupe config delete-context NAME`

Remove a context. Clears its token from keyring/plaintext.

```bash
$ kupe config delete-context old-tenant
Context "old-tenant" removed.
```

Prompts on TTY; requires `--yes` on non-TTY.

### `kupe config get KEY` / `kupe config set KEY VALUE`

Dotted-path access to the current context or preferences.

Context keys: `apiUrl`, `tenant`, `tokenRef` (read-only), `user`, `signupUrl`.
Preference keys: `output`, `color`, `wait`, `waitTimeout`.

```bash
$ kupe config get contexts.prod.apiUrl
https://api.kupe.cloud

$ kupe config set contexts.dev.signupUrl signup.staging.kupe.cloud

$ kupe config set preferences.waitTimeout 15m

$ kupe config get preferences.output
table
```

Invalid keys exit with code `2`.

---

## Refusals shared by clusters and databases

Every `kupe cluster` and `kupe database` command maps the refusals both
services share the same way. The API's message is the error text; the hint is
the next step. kupe-api's error `code` decides; an older kupe-api that sends
only the platform's sentence is matched on that sentence instead.

| Refusal (`code`, HTTP status) | Exit | Hint |
| --- | --- | --- |
| Creation paused (`creation_paused`, 400) | `7` | retry later; status page link |
| Databases switched off on the platform (`databases_unavailable`, 404) | `4` | a platform setting: retrying will not help; existing databases can still be listed, unprotected and deleted, their bindings deleted or narrowed, and manual backups listed and deleted |
| Backups switched off on the platform (`backups_unavailable`, 400), for a database create or update that sets a backup flag, a manual backup or a restore | `7` | a platform setting: retrying will not help; existing manual backups can still be listed and deleted |
| The platform cannot take manual backups or restore yet (`backups_unavailable`, 404), or a kupe-api that predates them | `7` | — (the message is "this platform does not offer database backups yet", or "...database restores yet" for a restore) |
| The cluster or database is being deleted (`terminating`, 409) | `5` | `kupe <noun> wait NAME --for deleted` |
| The tenant is being deleted (`tenant_terminating`, 409) | `5` | — |
| The tenant is suspended (`tenant_suspended`, 409) | `5` | contact support |
| No payment method yet (`payment_setup_required`, 409) | `5` | add one on the console's Billing page |
| This billing period's credit can't cover it while overage is off (`credit_exhausted`, 409) | `5` | turn on overage on the console's Billing page |
| The spend cap can't cover it (`spend_cap_reached`, 409) | `5` | raise the spend cap on the console's Billing page |
| The plan's count limit (`plan_limit_reached`, 400) | `5` | for a cluster, delete one or upgrade the plan. For a database: "Deleting a database also deletes its automatic backups. If you are restoring, read the restore guide before you delete anything." |
| kupe-api temporarily unavailable (503, including "the tenant's database limit is still being set up") | `7` | retry in a few seconds |

The tenant and credit refusals cover growing an existing cluster or database
(a larger size, high availability on) as well as creating one. The credit
refusals name no amount; the platform's sentence ends "or wait until <date>"
only when waiting for the next period would admit the request, and the CLI
adds no wait of its own. Creates and updates are
never retried automatically: a 503 on one is reported with the hint, so a
script can decide to retry.

---

## `kupe cluster` — Cluster lifecycle

`kupe cluster tag set|remove|clear` edits user tags; see [tag commands](#tag-commands).

### `kupe cluster list`

List clusters in the current tenant. Default table columns (from `GET /api/v1/tenants/{tenant}/clusters`):

```
NAME        TYPE     VERSION   PHASE        CPU   MEM    AGE
prod        shared   1.36      Running      4     16Gi   12d
staging     shared   1.36      Running      2     8Gi    5d
ephemeral   shared   1.36      Provisioning 2     4Gi    3m
```

With `-o wide`, adds `ENDPOINT`, `K8S-VERSION` (the actual running version from `status.kubernetesVersion`), and `STORAGE`.

With `-o name`, one cluster name per line — pipe-friendly for loops:

```bash
kupe cluster list -o name | xargs -I{} kupe cluster delete {} --yes
```

With `-o json`, full resource objects.

**Flags:**

| Flag | Description |
|------|-------------|
| `--phase PHASE` | Filter to a single phase (`Pending`, `Provisioning`, `Running`, `Degraded`, `Terminating`). Client-side filter. |

### `kupe cluster get NAME`

Get a single cluster. Default renders a compact details block; use `-o yaml` or `-o json` for the full resource.

```bash
$ kupe cluster get prod
Name:               prod
Display Name:       Prod
Type:               shared
Version:            1.36 (running 1.36.6)
Phase:              Running
High Availability:  off
Version Support:    supported until 2027-06-28
Endpoint:           https://prod.acme.clusters.kupe.cloud
CPU:                4
Memory:             16Gi
Storage:            100Gi
Created:            2026-04-08T09:00:00Z (12d ago)
```

`Version Support` shows the Kubernetes end-of-support state and date (`supported until`, `ends`, `ended`, or the platform's message when the version is no longer supported). It is omitted when the platform sets none. `-o json` / `-o yaml` carry `status.versionEndOfSupport` and the `VersionEndOfSupport` entry in `status.conditions`.

`Automatic Upgrade` shows when the platform will move the cluster to the next Kubernetes minor version (for example `to 1.37 on or after 2027-06-28 06:00 UTC`, always in UTC). It is omitted when no upgrade is scheduled or automatic upgrades are paused. `-o json` / `-o yaml` carry `status.automaticUpgrade` (`from`, `to`, `at`, `paused`).

Exits `4` if the cluster doesn't exist.

### `kupe cluster create NAME`

Create a new cluster. Waits for `status.phase=Running` by default (see [output.md](./output.md) for TTY/CI rendering).

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `--type TYPE` | `shared` | `shared` or `dedicated`. Most users can omit this. |
| `--display-name NAME` | — | **Deprecated, ignored.** Clusters have no separate display name; NAME is used everywhere. |
| `--version VERSION` | latest | Target Kubernetes version (e.g., `1.36`). Defaults server-side. |
| `--cpu-limit QUANTITY` | required | CPU limit (e.g., `2`, `500m`, `1.5`). |
| `--memory-limit QUANTITY` | required | Memory limit (e.g., `8Gi`, `512Mi`). |
| `--storage-limit QUANTITY` | required | Storage limit (e.g., `50Gi`). |
| `--high-availability` (alias `--ha`) | `false` | Provision a 3-replica HA control plane, on plans that include it. Adds an hourly charge. |
| `--wait` | `true` | Wait for `status.phase=Running`. |
| `--wait-timeout DURATION` | `30m` | Give up after this long. Exits `8`. |
| `-o, --output FORMAT` | table | Output format: `table`, `json`, `yaml`, `go-template=...`. `-o jsonpath` is not supported and is refused. |

**Errors** (besides the [shared refusals](#refusals-shared-by-clusters-and-databases)):

| Refusal (`code`, HTTP status) | Exit | Hint |
| --- | --- | --- |
| HA on a plan without it (`HA_NOT_IN_PLAN`, 400) | `5` | create without `--high-availability`, or upgrade the plan |

Quantity formats match Kubernetes conventions and the regex constraints in [kupe-control-operator/api/v1alpha1/managedcluster_types.go](https://github.com/kupecloud/kupe-control-operator/blob/main/api/v1alpha1/managedcluster_types.go) (`ClusterResources`).

Chain with `kupe cluster kubeconfig NAME --merge` to land a usable kubectl
context after the Running wait completes:

```bash
kupe cluster create prod --cpu-limit 2 --memory-limit 8Gi --storage-limit 50Gi \
  && kupe cluster kubeconfig prod --merge
```

**Example:**

```bash
$ kupe cluster create prod --version 1.36 \
    --cpu-limit 4 --memory-limit 16Gi --storage-limit 100Gi
Name:         prod
Display Name: prod
Type:         shared
Version:      1.36 (running 1.36.6)
Phase:        Running
Endpoint:     https://prod.acme.clusters.kupe.cloud
CPU:          4
Memory:       16Gi
Storage:      100Gi
Created:      2026-04-08T09:00:00Z (12d ago)
```

In CI/non-TTY, progress is written to stderr and the final resource render remains on stdout:

```
[00:00] Pending
[00:04] Provisioning
[02:04] Running
[02:04] cluster prod ready
```

**Exit codes:** `0` success, `2` invalid flags or a spec the API rejected (the
hint names the flags to check), `5` on 409 (name exists), a tenant or plan
refusal ([shared refusals](#refusals-shared-by-clusters-and-databases)), or
high availability on a plan without it (`HA_NOT_IN_PLAN`), `7`
while the platform pauses cluster creation (`400 creation_paused`; the API's
message and a hint to retry later), on a 503, or when kupe-api stays
unreachable for 90 seconds while waiting ("lost contact with kupe-api while
waiting"), `8` on timeout,
`130` Ctrl+C while waiting (creation continues), `1` when the cluster enters
`Degraded` (`cluster "NAME" entered Degraded state`, hint: `kupe cluster get
NAME`).

### `kupe cluster update NAME`

Patch a cluster's version or resources. Uses ETag/If-Match internally (see [api-client.md](./api-client.md)).

**Flags:**

| Flag | Description |
|------|-------------|
| `--version VERSION` | New Kubernetes version. |
| `--cpu-limit QUANTITY` | New CPU limit. |
| `--memory-limit QUANTITY` | New memory limit. |
| `--storage-limit QUANTITY` | New storage limit. |
| `--if-match ETAG` | Require the given ETag; fail with `5` on mismatch. |
| `--force` | Skip the ETag read-modify-write cycle. |
| `--wait`, `--wait-timeout` | As per `create`. |
| `-o, --output FORMAT` | Same single-resource formats as `create`. |

```bash
$ kupe cluster update prod --version 1.36
Name:         prod
Version:      1.36 (running 1.36.6)
Phase:        Running
```

By default the command waits until the change is in effect: the platform has
applied it (`status.observedGeneration` reaches the generation the change
produced) and the cluster is `Running`. A `Degraded` phase counts only once
the platform has applied the change, so a status read from before the change
never fails the wait. The platform can still report the failure from before
the change in the pass that applies it, so the wait rides out `Degraded` for 2
minutes (the platform's own grace for a recently healthy cluster) and exits
`1` if it lasts longer. A change the platform never applies ends in exit `8`
at `--wait-timeout`.

**Exit codes (waiting):** `1` when the cluster stays `Degraded` for 2 minutes
once the change is applied, or starts being deleted, `7` lost contact with
kupe-api, `8` on timeout, `130` Ctrl+C (the update continues).

### `kupe cluster delete NAME`

Delete a cluster. Prompts on TTY; requires `--yes` on non-TTY.

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `--yes`, `-y` | off | Skip confirmation. |
| `--wait` | `true` | Wait for the resource to be gone (404). |
| `--wait-timeout` | `10m` | |

```bash
$ kupe cluster delete prod
? This will delete cluster "prod" (tenant acme-corp). Type the name to confirm: prod
```

`--wait=false` returns immediately with `cluster/prod delete requested` on stdout. The wait path uses stderr progress and does not print an extra stdout line after the resource is gone.

**Exit codes:** `5` when the cluster kept changing while kupe-api deleted it
(hint: retry). Waiting: `7` lost contact with kupe-api, `8` on timeout, `130`
Ctrl+C (deletion continues).

### `kupe cluster kubeconfig NAME`

Retrieve a kubeconfig for the cluster. Default: print full kubeconfig YAML to stdout, in exec-plugin form (no bearer token; kubectl calls `kupe auth get-token`).

The API endpoint returns only `{endpoint, certificateAuthority}`; the CLI assembles the full kubeconfig locally.

**Flags:**

| Flag | Description |
|------|-------------|
| `--merge` | Merge into `$KUBECONFIG` (or `~/.kube/config`) instead of printing. |
| `--context-name NAME` | Context name in the generated kubeconfig (default: `kupe-<tenant>-<cluster>`). |
| `--user-name NAME` | User entry name (default: same as context). |
| `--cluster-name NAME` | Cluster entry name (default: same as context). |
| `--embed-token` | Embed the current bearer token instead of the default exec-plugin form. The file is a secret and a warning is printed; for throwaway containers without the `kupe` binary. |
| `--force` | Overwrite an existing context of the same name. |
| `--force-overwrite` | If the existing kubeconfig is corrupt, discard it and start fresh. |

**Examples:**

```bash
# Print to stdout
kupe cluster kubeconfig prod > /tmp/kc
KUBECONFIG=/tmp/kc kubectl get pods

# Merge into the standard kubeconfig
kupe cluster kubeconfig prod --merge
kubectl --context kupe-acme-corp-prod get pods

# Throwaway container without the kupe binary: embed the token
kupe cluster kubeconfig prod --embed-token > /tmp/kc
```

Exits `7` (Unavailable) if the cluster is not yet ready to return a kubeconfig — pair with `kupe cluster wait` in scripts.

### `kupe cluster wait NAME`

Block until the cluster reaches a target phase.

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `--for PHASE` | `running` | `running`, `pending`, `provisioning`, `upgrading`, `degraded`, `terminating`, or `deleted`. |
| `--timeout` | `30m` | Exit `8` if not reached. |

```bash
$ kupe cluster wait prod --for running --timeout 10m
cluster/prod running
```

Ctrl+C exits `130` cleanly with a hint. A cluster that enters `Degraded`
while waiting for another phase exits `1` (`--for degraded` succeeds instead);
kupe-api unreachable for 90 seconds exits `7`.

### `kupe cluster access-tokens`

Cluster access tokens are kubeconfig credentials for Terraform, CI and other
automation that runs kubectl or a Kubernetes client against one cluster
without a person signed in. A token acts as the `admin` role inside the
cluster until it expires (1 to 365 days; without `--expires-in-days` the
platform's default lifetime applies) or is revoked. Tokens
belong to the tenant: removing or demoting the member who created one does
not revoke it. `access-token` and
`access-tokens` are the same command.

| Command | What it does |
| --- | --- |
| `kupe cluster access-tokens create CLUSTER --name NAME [--role admin] [--expires-in-days D] [--wait-timeout 2m] [--merge [--context-name N] [--user-name N] [--cluster-name N] [--force] [--force-overwrite]] [-o json]` | Creates a token (admins only), waits until the cluster has issued it, collects it once and prints its kubeconfig. |
| `kupe cluster access-tokens list CLUSTER [-o wide\|json\|yaml]` | `ID`, `NAME`, `ROLE`, `CREATED-BY`, `EXPIRES` (date), `STATUS`; wide adds `CREATED` (date). Every member can list. Never a token. |
| `kupe cluster access-tokens get CLUSTER ID [-o …]` | One token, never the token itself. An ID of another cluster exits `4`. |
| `kupe cluster access-tokens revoke CLUSTER ID [--yes]` | Admins only. Asks for `yes` (`--yes` skips; required off a TTY). Stdout: `access-token/ID revoked`. |

`STATUS` is `Pending` until the cluster issues the token, then `Ready`;
`Collected` once its kubeconfig was handed over; `Failed` when it can never
work; `Revoking` while a revoke takes effect.

**`create`:**

1. Checks the flags (exit `2`): `--name` is 1 to 128 printable characters;
   `--role` is `admin` (hint: `v1 tokens are admin only`); `--expires-in-days`
   is 1 to 365 and sent only when given; `--wait-timeout` is more than 0;
   `-o` is `text` or `json`, and `-o
   json` with `--merge` is refused; the `--merge` naming and force flags need
   `--merge`. With `--merge`, a kubeconfig that already has an entry of an
   overridden name (without `--force`) or cannot be parsed (without
   `--force-overwrite`) exits `5` before the token is created.
2. Creates the token, then polls it every 2 seconds until it is `Ready`, for at
   most `--wait-timeout` (default `2m`). 5xx, 429 and failures that never
   reached kupe-api are retried.
3. Collects it once. A collect answered `ACCESS_TOKEN_NOT_READY` goes back to
   waiting within the same deadline.
4. Prints the kubeconfig alone on stdout, in one write, so
   `kupe cluster access-tokens create dev --name ci > ci.kubeconfig` works. On a
   TTY, stderr adds `Store this kubeconfig now: it is shown only once.`, the
   ID, the expiry and `Revoke with: kupe cluster access-tokens revoke CLUSTER ID`.
   `-o json` prints `id`, `cluster`, `name`, `role`, `createdBy`, `createdAt`,
   `expiresAt`, `token` and `kubeconfig`. `--merge` writes it into
   `$KUBECONFIG` (or `~/.kube/config`) as `kupe-<tenant>-<cluster>-<id>` (never
   the `kupe-<tenant>-<cluster>` context `kupe cluster kubeconfig --merge`
   writes), makes it current and prints `Merged "…" into …` on stderr; the
   token is printed nowhere.

A token `create` made and could not hand over is revoked (a 10-second revoke
that survives Ctrl+C):

| What happened | Exit | Message |
| --- | --- | --- |
| Not `Ready` within `--wait-timeout` | `8` | `the cluster did not issue the access token in time; it was revoked` |
| The token is `Failed` | `1` | `the cluster could not issue the access token; it was revoked` |
| Ctrl+C | `130` | `stopped waiting for the access token; it was revoked` |
| The collect answered `410` | `5` | `the access token was already collected elsewhere; it was revoked. Create another.` |
| A collect response was lost in transit (a network failure or 5xx), then `410` | `5` | `the access token could not be delivered and was revoked` |
| Stdout could not take the kubeconfig or `-o json` (full disk, closed pipe) | `1` | `the kubeconfig could not be written to stdout, so the access token was lost; it was revoked` |
| `--merge` could not write the file | the write's | `the kubeconfig could not be written, so the access token was lost; it was revoked` |
| Any other refusal of the wait or collect | the refusal's | `the access token was not handed over; it was revoked: …` |

When the revoke itself fails, `it was revoked` becomes `revoking it failed
(…); revoke it with:  kupe cluster access-tokens revoke CLUSTER ID --yes`.

The token and the kubeconfig are never written to a log line, a `-v` trace,
an error or the CLI's config file; `--merge` writes them only into the
kubeconfig.

**Refusals:**

| Refusal (`code`, HTTP status) | Exit | Hint |
| --- | --- | --- |
| The cluster already has as many tokens as the platform allows (`ACCESS_TOKEN_LIMIT_REACHED`, 409; the message gives the number) | `5` | `kupe cluster access-tokens list CLUSTER` |
| Expiry out of range (`ACCESS_TOKEN_EXPIRY_INVALID`, 400) | `2` | — |
| Already collected (`ACCESS_TOKEN_ALREADY_COLLECTED`, 410) | `5` | revoke it and create another |
| Could not be issued (`ACCESS_TOKEN_FAILED`, 409) | `1` | revoke it and create another |
| Collect by anyone but its creator (`ACCESS_TOKEN_COLLECT_CREATOR_ONLY`, 403) | `3` | — |
| Create or revoke by a member who is not an admin (403, `admin access required`) | `3` | only tenant admins can create and revoke cluster access tokens |
| The cluster is being deleted, or the token is being revoked (`terminating`, 409) | `5` | — (the message says which) |
| A cluster or token that does not exist (404) | `4` | — |

`ACCESS_TOKEN_NOT_READY` (409) never reaches the user: `create`'s wait
absorbs it. The tenant refusals and a 503 are the
[shared refusals](#refusals-shared-by-clusters-and-databases).

---

## `kupe apikey` — API key management

Creates tenant-scoped API tokens. Keys are returned **once** at creation — there is no "show me the key again" endpoint, by design.

### `kupe apikey list`

List keys (metadata only — the secret portion is not retrievable after creation).

```
ID        NAME      ROLE      CREATED-BY       LAST-USED  AGE
8f2a3e7c… ci-prod   admin     billy@acme.com   3d ago     12d
c91b49aa… readonly  readonly  billy@acme.com   never      12d
```

With `-o wide`, adds `EXPIRES` and `ID-FULL`. With `-o json`, full metadata.

### `kupe apikey create`

Mint a new key. Prints the raw key once to stdout.

**Flags:**

| Flag | Description |
|------|-------------|
| `--name NAME` | Display name (required). |
| `--role ROLE` | `admin` or `readonly` (default `readonly`). |
| `--expires-at DATE` | RFC3339 date or duration (`30d`, `90d`). Default: never. |

```bash
$ kupe apikey create --name "CI Pipeline" --role admin --expires-at 90d

kupe_8f2a_k3mVb9xQpA7...
```

On a TTY, the CLI also prints metadata and a copy-now warning to stderr. With `-o json`, stdout contains the same data as JSON, including `"token"`.

**CI example:**

```bash
TOKEN=$(kupe apikey create --name ci-$GITHUB_SHA --role admin --expires-at 7d -o json | jq -r .token)
```

### `kupe apikey delete ID`

Revoke a key.

```bash
$ kupe apikey delete 8f2a3e7c-...
apikey/8f2a3e7c-... revoked
```

Prompts on TTY; requires `--yes` on non-TTY.

---

## `kupe run-name` — Claim and manage kupe.run names

Use the bare name, such as `shop` for `shop.kupe.run`. The group also
accepts `kupe run-names` and `kupe rn`.

| Command | Behaviour |
|---------|-----------|
| `kupe run-name check NAME` | Check availability. Use `-o json` for `name`, `available`, and `reason`. |
| `kupe run-name create NAME --cluster C` | Claim or reclaim the name on cluster C. Alias `claim`. |
| `kupe run-name list` | List the tenant's run names. |
| `kupe run-name get NAME` | Show one run name. |
| `kupe run-name update NAME --cluster C` | Move the name to cluster C. Alias `move`. |
| `kupe run-name delete NAME` | Release the name. Alias `release`. |

`check` exits 0 when the name is available and 5 when it is taken, reserved,
or invalid. An unavailable result is reported on stderr. With `-o json`,
stdout still contains the result. During the 30-day cooldown, the tenant
that released a name can claim it again. An availability check can succeed
even if the plan or target cluster prevents the claim. A name your tenant
already holds is reported as taken. Repeating `create` on the same cluster
succeeds.

```sh
kupe run-name check shop && kupe run-name create shop --cluster east
kupe run-name get shop -o json
kupe run-name update shop --cluster west
kupe run-name delete shop --yes
```

`list` and `get` show name, hostname, cluster, state, used by, and age.
States are `Pending`, `Bound`, `InUse`, and `Released`. Use `-o json` on
`create`, `list`, `get`, or `update` to read the API fields.

`update` reads the current ETag and sends it with the move. A mismatch
triggers one read and retry. A second mismatch exits 5. Use `--force`
to send the move without the ETag precondition.

`delete` asks you to type `yes` on a TTY and requires `--yes` in
non-interactive use. It also succeeds if the name is already released.

API refusals display the server's message. An in-use refusal also lists the
objects using the name. An invalid name refused by the API exits 2. A taken,
held, in-use, released, or reserved name, a release or plan limit, and an
unavailable cluster exit 5. Tenant suspension, tenant termination and missing
payment setup also exit 5. A busy run-name service exits 7.
See [Troubleshooting run names](../runbooks/run-names.md).

---

## `kupe secret` — Secret definitions and delivery

`kupe secret tag set|remove|clear` edits user tags; see [tag commands](#tag-commands).

A secret definition names a Vault path and the cluster namespaces that receive
its values. Deleting the definition keeps the stored values.

### `kupe secret list`

List every secret in the tenant. `DELIVERED` counts current targets reported as
`Synced`; `PHASE` is the platform's aggregate phase.

```text
NAME         PHASE     DELIVERED  AGE
mydb-pass    Active    1/1        3d
api-key      Degraded  1/2        12d
```

`-o wide` adds `PATH` and the target `CLUSTERS`.

### `kupe secret get NAME`

Show the path, phase and each target's cluster, namespace, effective secret name,
selected keys (`all` for the whole entry), phase and reason. A removed target
stays visible as `Withdrawing` until the platform's copies are removed.
The copy in the cluster is removed afterwards, and can remain while the cluster
is unavailable. Unknown reasons are printed unchanged.

Table output omits refresh tokens and delivery timestamps. `-o json` and `-o yaml`
include the complete status.

### `kupe secret create NAME`

Register a secret definition. The values must already exist at its Vault path.

| Flag | Default | Description |
|------|---------|-------------|
| `--path PATH` | — | Vault path containing the values; required. |
| `--sync CLUSTER:NAMESPACE[:SECRET_NAME]` | none | Target namespace; repeatable. The secret name defaults to NAME. |
| `--sync-key CLUSTER:NAMESPACE:KEY` | all keys | Selected key for a target included with `--sync`; repeatable. |
| `--wait` | `true` | Wait until the current definition is delivered. |
| `--wait-timeout` | `5m` | Stop waiting after this duration. Delivery continues. |

```bash
kupe secret create api-key --path apps/shop/api \
  --sync europe:production --sync-key europe:production:API_KEY
```

Selected keys use 1–253 letters, digits, `-`, `_` or `.`. A key cannot be `.` or
`..`, or start with `..`. A target accepts at most 64 distinct keys, and a
secret accepts at most 1,024 selected keys across its targets.

Seed values with `kupe secret values set --path PATH --expected-version 0 --file values.json`.

### `kupe secret update NAME`

Replace the target list with `--sync`. A retained cluster and namespace keeps
its current selected keys. Use `--sync-key` to replace that selection, or
`--all-keys CLUSTER:NAMESPACE` to send the whole entry. The two flags cannot name
the same target; both must name a target included with `--sync` in this command.

The command reads the current definition and retries a version conflict once.
Repeated contention exits 5. It waits for delivery by default, with the same
`--wait` and `--wait-timeout` flags as create. At least one `--sync` is required;
to clear every target, delete the definition and recreate it without `--sync`.

```bash
kupe secret update api-key --sync europe:production --all-keys europe:production
```

### `kupe secret refresh NAME`

Request the current stored values and wait for delivery by default. `--wait`
defaults to `true` and `--wait-timeout` to `5m`. A newer refresh replaces the
requested one; the wait follows it and prints a notice once when it changes.

`-o json` or `-o yaml` returns `secret`, `requestedAt` and `delivered`. If the API
does not report refresh progress, the command prints `refresh requested` and
returns without waiting.

### `kupe secret wait NAME`

Wait for `--for delivered` (the default) or `--for deleted`. `--timeout` defaults
to `30m`. Delivery requires the current generation, phase `Active`, a `Synced`
entry for every current target, and no `Withdrawing` entry. A `TargetConflict`
on a current target stops the wait and names the target. Other failures,
including `ProviderError`, are waited out: adding missing values or keys can
resolve them. A definition entering `Deleting` ends a delivery or refresh wait.

A timeout exits 8 and gives `kupe secret get NAME` as the status check. Waiting
does not cancel delivery or withdrawal.

### `kupe secret delete NAME`

Delete the definition and wait until the definition is gone. Stored
values are kept. The platform withdraws its copies from each namespace.

`--wait` defaults to `true` and `--wait-timeout` to `5m`. A timeout exits 8;
the platform keeps removing copies. With `--wait=false`, the command prints
`secret/NAME delete requested`. It prints `secret/NAME deleted` after confirming
removal. Prompts on TTY; pass `--yes` in non-interactive environments.

### `kupe secret values get (NAME | --path PATH)`

Read an entry's metadata: path, version, updated time, deleted flag and the
secret definitions that use it. This command never requests or prints values.
Use either a definition name or `--path`, and `-o json|yaml` for structured output.

### `kupe secret values set (NAME | --path PATH)`

Replace all values. Keys left out of the input are removed. Read the current
version with `values get`, review it, then supply `--expected-version N`.
Version `0` creates an entry only if it does not exist. Saving updates the copy
in each cluster. An app's running pods keep the old values until you run
`kupe app retry` or redeploy from the console.

Exactly one of `--file FILE` or `--stdin` is required. Input must be a non-empty
JSON object with unique keys and string values, at most 512 KiB. Keys must be
valid Kubernetes ConfigMap keys. Values are never accepted as arguments or
printed.

```bash
kupe secret values get orders
kupe secret values set orders --expected-version 3 --file values.json
kupe secret values set --path team/orders --expected-version 0 --stdin <<'JSON'
{"FIELD_A": "synthetic-example"}
JSON
```

Success prints `secret values at PATH saved as version V`. Structured output
contains `path`, `version` and `refreshRequested`. A hint names the definitions
requested to refresh and points at `kupe secret wait NAME --for delivered`;
the write command does not wait for delivery.

A version conflict exits 5. With `--expected-version 0`, the message is
"values already exist at PATH", with the hint "`kupe secret values get` shows
the current version; review it, then pass it as --expected-version". For a
positive expected version, the message stays "the values at PATH changed since
version N".

An unconfirmed write exits 7 and says "the write may or may not have been saved".
Run `values get` and compare the version before deciding whether to write again.
This also covers a transport error or reset after sending the write, an attempt
timeout, a context error, or a 5xx without a known code. These errors never show
raw transport text or an ingress HTML body. PUT is not retried after a
server error, connection reset or attempt timeout. A limiter refusal (429)
allows one retry because it happens before the handler runs.

### `kupe secret purge --path PATH [--yes]`

Permanently delete every version of an entry. Deleting a definition keeps its
values; purge removes them. Purge first reads metadata and refuses if a secret
definition still uses the path. The server checks references again.

The warning says `permanently deletes every version of PATH; this cannot be
undone`. Type the path to confirm, or pass `--yes` in scripts. The server
checks the version just read before purging; the check and purge are separate.
Optional `--expected-version N` supplies the script's reviewed version instead.
A changed version exits 5: "PATH is no longer at the version being purged;
run purge again". This applies to both the read and the pinned version.

```bash
kupe secret purge --path team/orders
kupe secret purge --path team/orders --expected-version 4 --yes
```

A delete whose outcome is unknown is not retried automatically. A transport or
context error, a 5xx without a known code, or `vault_unavailable` after sending
the delete exits 7: "repeat the command to confirm". If that repeat reads a 404,
it exits 4: "no values at PATH; nothing to purge". `vault_not_configured` remains
unavailable; it does not mean the entry is absent.

Reserved platform paths are refused locally, including literal `.` and `..`
segments. When Vault is switched off, all three commands exit 7 with
"Vault is not available on this platform".

---

## `kupe app` — Apps

`kupe app tag set|remove|clear` edits user tags; see [tag commands](#tag-commands).

An app is one stateless web service deployed from an existing image into one or
more environments. Each environment runs on a cluster you choose. Deleting an
app never deletes a cluster. `apps` is an alias for `app`.

- `kupe app list` lists apps; `kupe app get NAME` includes each environment's name,
  phase and address. Both support `-o json|yaml`.
- `kupe app create NAME` creates an app with deletion protection on. Pass
  `--no-deletion-protection` to create it unprotected.
- `kupe app update NAME --deletion-protection=false` turns protection off.
- `kupe app delete NAME` deletes every environment first, with its namespace and
  everything in it. Each environment's own Vault entry (`apps/APP/ENV`), where
  its secrets are stored by default, is permanently deleted unless a secret
  or another environment outside that environment still uses it. If Vault
  refuses the delete, or keeps failing for about five minutes, the environment is
  still deleted and the entry is left; remove it with
  `kupe secret purge --path apps/APP/ENV`. Clusters and other Vault entries are
  kept. Turn protection off on the app and every environment first. The
  confirmation names the app's environments, and the delete sends exactly that
  list: if an environment is added or removed, or the app changes, before the
  delete is sent, nothing is deleted and the command exits `5` so you can review
  again. Type the app name to confirm, or pass
  `--yes` (required without a TTY). The command waits until the app is gone;
  `--wait=false` returns when deletion is accepted.

### `kupe app env`

`kupe app env tag set|remove|clear` edits user tags; see [tag commands](#tag-commands).

`environment` is an alias for `env`.

```bash
kupe app env list shop
kupe app env get shop production -o json
kupe app env create shop production -f environment.yaml
kupe app env create shop staging -f - < environment.yaml
kupe app env update shop production --set-env LOG_LEVEL=info
kupe app env update shop production --unset-env OLD_SETTING
kupe app env update shop production --min-pods 2 --max-pods 6 --cpu-percent 70
kupe app env update shop production --no-autoscaling --replicas 2
kupe database create orders
kupe app env update shop production --database main=orders
```

Create and update accept a YAML or JSON specification with `-f FILE`; `-f -`
reads stdin. Unknown fields, duplicate fields and multiple documents are refused.
The file uses the API fields `environment` (create only), `cluster` (create only),
`deletionProtection`, `runtime`, `secrets`, `domains`, `tags` (create only) and `databases` (a list of
`{name, database, logicalDatabase, env}`). Flags override file values.
Files are bounded to 1 MiB.

| Flag | Meaning |
| --- | --- |
| `--cluster NAME` | Destination cluster; create only. |
| `--image DIGEST` | Immutable image digest reference. Tags are refused. |
| `--port N`, `--replicas N` | Port the app listens on and pod count (1–10); the pod count is not used while autoscaling is on. |
| `--min-pods N`, `--max-pods N` | Fewest and most pods when autoscaling (1–10). To turn autoscaling on, pass both. When it is on, pass either to change one. |
| `--cpu-percent N` | Average CPU use, as a percentage of the CPU request, that autoscaling aims for (10–100, default 70). |
| `--no-autoscaling` | Stop autoscaling on update and run a fixed number of pods (`--replicas`, or the current count). Cannot be combined with the three flags above. |
| `--cpu`, `--memory` | CPU and memory requests per replica. |
| `--cpu-limit`, `--memory-limit` | CPU and memory limits per replica. |
| `--set-env NAME=VALUE` | Set or replace a literal variable; repeatable. |
| `--secret NAME=VAULT_PATH` | Declare a Vault reference; repeatable. |
| `--secret-env VAR=SECRET:KEY` | Use a declared secret key; repeatable. |
| `--domain HOST` | Add an exact hostname; repeatable. |
| `--readiness tcp\|http:/path` | Set the readiness check. |
| `--database CONNECTION=DATABASE[/POSTGRES_DATABASE][:VARIABLE]` | Connect a database; repeatable. `VARIABLE` defaults to `DATABASE_URL`. |
| `--unset-env NAME`, `--remove-secret NAME`, `--remove-domain HOST` | Remove one entry on update. |
| `--remove-database CONNECTION` | Remove a database connection by name on update. The database and its backups stay. |
| `--no-deletion-protection` | Turn deletion protection off. |
| `--deletion-protection=BOOL` | Turn protection on or off on update. |
| `--wait`, `--wait-timeout` | Wait by default; timeout defaults to 30m. |

#### Database connections

The CLI does not create databases. Create one with `kupe database create`, then
connect it with `--database`. The platform delivers the connection URL to the
app in the variable you name:

```bash
kupe database create orders
kupe app env update shop production --database main=orders
kupe app env update shop production --database reports=orders/analytics:REPORTS_URL
```

- `main=orders` connects database `orders` as connection `main`, in
  `DATABASE_URL`. `/analytics` selects one of the database's logical databases
  and `:REPORTS_URL` names the variable.
- A connection that already exists keeps its database and logical database;
  repeating it with a different `:VARIABLE` changes only the variable. Repeat
  `/POSTGRES_DATABASE` as well when the connection has one, for example
  `--database reports=orders/analytics:NEW_URL`. To point it at another
  database or logical database, remove it with `--remove-database` and add it
  again in a second update. `--database` and `--remove-database` cannot name the
  same connection in one command.
- The CLI checks these before the request, in the API's order and with its
  sentences: at most 5 connections; connection names are unique lowercase labels
  of at most 55 characters; the database is a valid database name; a logical
  database starts with a lowercase letter and uses lowercase letters, digits and
  underscores (at most 53); a variable is a valid name that does not repeat
  across connections or collide with a `runtime.env` name; each database (and
  logical database) is connected once per environment. The API stays
  authoritative and does not check that the database exists, so a missing one
  shows in the `Database status` row of `env get`.
- `env get` shows `Databases` (`main orders/shop DATABASE_URL`) and
  `Database status` (`main Ready`, or `main Pending (message)`). `-o json|yaml`
  carry the API fields, including the delivered Secret names
  (`runtimeSecret`, `migrationSecret`), never values.
- Removing a connection keeps the database and its backups. It does not revoke
  the database's owner password that migrations use; rotating that password is
  database-wide, and two apps on one database share it.
- `APP_DATABASE_DUPLICATE` exits 2 with a hint to remove the extra connection.
  `APP_DATABASE_ENV_CONFLICT` and `APP_DATABASE_SECRET_IN_USE` keep the API
  message; `databases_unavailable` exits 4.

The hidden `--env` alias for `--set-env` has been removed. Use `--set-env` on
create, update and deploy; `--env` is now refused as an unknown flag.

On create, unset resources default to requests `50m`/`64Mi` and limits `1`/`512Mi`.
On update, unset fields keep their current values. A request cannot exceed its
limit: for example, raising `--cpu` above the current limit also needs a higher
`--cpu-limit`. The command sends all four effective resource values together.

Updates preserve existing list entries when flags edit one entry. Lists supplied
in a file replace the whole list. Command and argument order and variable order
are kept. Cluster, environment name and deployment revision cannot be changed by
update. A version conflict is re-read once; a concurrent change to a field being
edited is refused instead of overwritten.

Create and update wait until the operator observes the new generation and the
phase settles. `--wait=false` returns at once. When an update requests a different
release, stderr prints `deploying release <n>`. Desired configuration, requested
release outcome, active release and recovery are shown separately by `env get`.
Domain status includes the DNS record to create. Secret status shows names and
missing keys; the CLI never fetches Vault values.

`kupe app env delete APP ENV` deletes the namespace and everything in it, and
permanently deletes the environment's own Vault entry (`apps/APP/ENV`), where
its secrets are stored by default, unless a secret or another environment
outside this one still uses it. If Vault refuses the delete, or keeps failing for
about five minutes, the environment is still deleted and the entry is left;
remove it with `kupe secret purge --path apps/APP/ENV`. The cluster, other Vault
entries and connected databases and their backups are kept; only the
environment's own database connections are removed. Turn protection off first,
remove secrets and database bindings you created yourself in the namespace (the
environment's own connections don't block it), then type the environment
name or pass `--yes`. It waits until the environment is gone; `--wait=false` returns
at acceptance. Both deletes use `--wait-timeout` (default 30m).

When an app operation answers `apps_unavailable`, the CLI preserves the API message
and exits 7. A plain missing app or environment exits 4.

### `kupe app deploy`

```bash
kupe app deploy --image ghcr.io/kupecloud/hello-kupe:1.8.3 --yes
kupe app deploy shop production --image "$IMAGE_DIGEST" --set-env LOG_LEVEL=info --port 8080 --replicas 2 --yes
```

<!-- Generated from kupe app deploy --help. -->
```text
Deploy an image, creating its app and environment when needed.
With no arguments in a terminal, choose an image, app, environment and cluster.
Flags provide the same inputs without questions. New environments default to
production. A missing cluster is created only with --create-cluster or an
explicit interactive choice. Every write follows one review and confirmation.

An existing environment keeps its configuration unless --image, --set-env,
--port or --replicas changes it. Use kupe app env update for other changes.
--dry-run checks and reviews the configuration without writing anything.
By default, wait for this release's outcome. Recovery still counts as failure.
Success prints the HTTPS address, or one compact result with -o json.

With no --image and a Dockerfile in the current directory, print how to build
and deploy it from CI.

Usage:
  kupe app deploy [APP [ENV]] [--image IMAGE] [flags]

Flags:
      --cluster string           Cluster for a new environment
      --cpu string               CPU request per replica
      --cpu-limit string         CPU limit per replica
      --create-cluster           Create the named cluster if missing (default dev)
      --domain stringArray       Add an exact hostname
      --dry-run                  Check and review the deployment without writing
  -h, --help                     help for deploy
      --image string             Image tag or digest reference
      --memory string            Memory request per replica
      --memory-limit string      Memory limit per replica
  -o, --output string            Output format: table | json | yaml | go-template=...
      --port int32               Port the app listens on (1-65535)
      --readiness string         Readiness check: tcp or http:/path
      --replicas int32           Number of pods (1-10). Not used while autoscaling is on (default 1)
      --secret stringArray       Declare a Vault reference: NAME=VAULT_PATH
      --secret-env stringArray   Set a secret reference: VAR=SECRET:KEY
      --set-env stringArray      Set a literal environment variable: NAME=VALUE
      --wait                     Wait for the requested release (default true)
      --wait-timeout duration    Give up waiting after this long (default 15m0s)
  -y, --yes                      Confirm the reviewed deploy
```

With no `--image`, the command reports the attempt to
`POST /tenants/{tenant}/app-deploys/without-image` with `{"detected":"dockerfile"}`
or `{"detected":"none"}`, once per run, after the client is built. A regular file
named exactly `Dockerfile` in the working directory counts as detected (no
walking, contents never read). In that case the CLI first prints build-in-your-CI
guidance to stderr, so `-o json` stays parseable. The existing behaviour then
continues unchanged: the misuse error when not interactive, the picker in a
terminal. The report is best effort: a 2 second cap, no retry beyond the
client's single 429 retry, every error ignored, nothing printed. It never
changes the exit code. With `--image` there is no check and no report.

Without APP, the image repository's last segment supplies the app name. The
command reuses an existing app or creates it. Without ENV, it uses the app's
only environment, or `production` when there are none. Several environments
need an interactive choice or an explicit ENV.

For a new environment, one existing cluster is selected automatically. Several
clusters need a choice or `--cluster`. A missing named cluster is refused unless
`--create-cluster` was passed. That flag defaults the cluster name to `dev`.
A terminal can offer to create `dev` when no clusters exist. Cluster creation
uses the plan's defaults and waits up to 30m for Running before proceeding.
Use `kupe cluster create` to choose cluster sizing or HA. New environments use
the image's only exposed TCP port. Images with none or several require `--port`
or a terminal answer. Resource defaults match `app env create`. The review previews the hostname
prefix when the tenant is known. The platform assigns the domain. The final
HTTPS address comes from environment status after deployment.

An existing environment keeps its resources, secrets, probes, commands,
arguments, domains and deletion protection. Only image, literal variables,
port and replicas may change here. Deploy refuses --replicas while autoscaling is on, and points to `kupe app env update APP ENV --no-autoscaling --replicas N`. Other runtime flags are refused with a
pointer to `kupe app env update`. Its cluster stays fixed. A tag resolves once.
A digest on the existing-environment path is used as supplied. New environments
resolve tags and digests through the image policy check.

A stale review prints the current configuration and exits 5, including with
`--yes`. Run the command again after reviewing it. An unchanged configuration
requests no release. With `--wait`, it waits for the current requested release.
A failed release exits 1 even when recovery restores the previous release.
A partial failure keeps created resources and prints a resume command. Literal
variable values are omitted. Set the mapped local placeholders before resuming.
Explicit context, tenant, API URL and config flags are retained. Tokens are omitted.

The default output is one HTTPS address. `--wait=false` prints the currently
known address, which may be empty before deployment settles. All forms now use
this compact `-o json` result, including explicit APP ENV invocations:

```json
{"app":"shop","environment":"production","cluster":"europe","release":"shop-production-1","image":"ghcr.io/acme/api@sha256:...","address":"https://shop.example.test","created":{"app":true,"environment":true,"cluster":false}}
```

YAML and Go templates retain the full environment object on every deploy form,
including `.Runtime.Image` in templates. For the full environment as JSON, use
`kupe app env get APP ENV -o json`.
Review and progress go to stderr. Stdout contains only the result. `--dry-run`
shows the checks and review on stderr with no stdout result or writes.

For `retry`, `wait` and `releases`, omit ENV when the app has exactly one
environment. The `app env` CRUD commands retain explicit environment arguments.

### `kupe app retry`

```bash
kupe app retry shop production --yes
kupe app retry shop production --yes --wait=false -o json
```

Retry reviews the current configuration and requests another deployment with its
reviewed version. It creates a Retry release by increasing the deployment revision,
which fetches fresh secret values and so applies values saved since the last release.
Confirmation, stale-review handling and wait defaults match `deploy`. With
`--wait=false`, output contains the accepted app, environment, generation and
deployment revision. An uncertain request outcome is never resubmitted; inspect
`kupe app env get APP ENV` and `kupe app releases APP ENV` before retrying.

### `kupe app wait`

```bash
kupe app wait shop production --for Succeeded --timeout 15m
```

Wait watches the environment's currently requested release and never changes the
environment. Deploy and retry use the same release wait after their accepted
generation has been observed. Successful recovery does not change a failed
requested release into success.

While the platform holds a release back, for example because it does not fit in
its cluster or a database is not ready, the wait prints the reason once, as
`release N is waiting: REASON`. A failed release's error gives the reason it failed
and suggests `kupe app releases APP ENV --number N`.

| Exit | Outcome |
| --- | --- |
| 0 | The requested release succeeded. |
| 1 | The requested release failed or was superseded. When available, output names the current newer requested release. |
| 7 | The requested release could not be identified after the environment changed. Inspect its current state before deploying again. |
| 8 | The wait timed out; the error names the release when observed, gives the reason when the platform is holding it back, and prints `kupe app wait APP ENV` to resume. |
| 130 | Waiting was interrupted; the deployment may still be in progress. |

Before a release has been identified, a newer environment generation can make the
accepted deployment's outcome unverifiable. A domain or deletion-protection change
can also cause this exit 7 result. Inspect the environment and release history;
the CLI does not claim that the accepted deployment failed or follow a later
deployment with the same runtime.

### `kupe app releases`

```bash
kupe app releases shop production
kupe app releases shop production 7 -o json
kupe app releases shop --number 7 -o json
```

History is newest first. It shows number, Deploy or Retry trigger, phase, recovery
on failed releases, image digest, start and completion times, and reason. Pass a
release number after APP and ENV to show one retained release. With a single
environment, use `--number N` to omit ENV for a detail lookup. Numeric environment
names keep their positional meaning. A positional number and `--number` together
are refused. A pruned number
exits 4. Recovery creates no additional release. JSON and YAML retain the flat
`runtime.image` configuration and separate release status.

### `kupe app image resolve`

```bash
kupe app image resolve ghcr.io/kupecloud/hello-kupe:1.8.3
kupe app image resolve ghcr.io/kupecloud/hello-kupe:1.8.3 -o json
```

Resolve prints the immutable digest reference, platforms, numeric user and exposed
TCP ports. JSON prints the resolution as returned by the API. Images must come
from an approved registry, support linux/amd64 and run with a non-root numeric `USER`.
The CLI explains missing or inaccessible images, registry unavailability, unsupported
platforms and policy refusals separately. A policy refusal names the rule the image
broke. Registry unavailability includes a parsed
Retry-After hint when the API supplies one. The hint keeps the server's interval,
including a rolling-hour image-resolution budget delay; invalid headers are omitted.

---

## `kupe job` — Jobs

Create a job to run one container on a cluster. Read its logs with kubectl
or in the console.

```sh
kupe job create nightly-report --cluster prod --namespace reports \
  --image registry.example/report:1.4 --command bin/report \
  --set-env MODE=full --secret-env DATABASE_URL=reports-db:uri \
  --schedule "0 2 * * *" --time-zone Europe/London --tag team=data
kupe job list --phase ready --tag team=data
kupe job get nightly-report
```

`list` filters by tag and by phase (`pending`, `ready`, `failed` or
`terminating`). `get NAME` shows the Ready condition's message. The
[output guide](./output.md) lists the columns and explains where variable
values appear.

### Create and update

`create NAME` requires `--cluster`, `--namespace` and `--image`. The CLI
resolves an image tag to a digest and prints it on stderr. The image must
run as a numbered non-root user. A digest is not checked for this.

`update NAME` reads the current job and sends only the requested fields.
If another writer changes the job, the CLI reads it again and retries once.
Changes apply to future runs.

| Flags | Effect |
| --- | --- |
| `--command VALUE`, `--arg VALUE` | Repeat each flag in order to replace the whole list. Use `--no-command` or `--no-args` to clear it. |
| `--set-env NAME=VALUE`, `--secret-env VAR=SECRET:KEY` | Set variables by name. Repeat for more variables. The Secret must be in the job's namespace. Remove a variable with `--unset-env NAME`. |
| `--service-account NAME` | Run as a ServiceAccount you created in the job's namespace. Anyone who can start the job, including a run-jobs API key holder, starts it with this access. Use `--no-service-account` for no cluster access. |
| `--cpu`, `--memory`, `--cpu-limit`, `--memory-limit` | Set resource requests and limits. An update keeps the other quantities. |
| `--timeout DURATION`, `--retries N` | Limit each run to a whole number of seconds from 1m to 24h. Allow 0 to 3 retries. |
| `--allow-run-input` | Let a caller supply input for a run. Use `--allow-run-input=false` to turn it off. |
| `--schedule CRON`, `--time-zone ZONE`, `--paused` | Set a schedule. The zone and paused flags require `--schedule`. Updating the cron expression keeps the current zone and paused state unless you change them. Use `--no-schedule` to remove it. |

A job can be Ready while its ServiceAccount is missing. Its runs then
fail after five minutes. Check the account exists and has the permissions
the job needs.

Create and update wait up to 10 minutes for the returned generation to
reach Ready. Use `--wait=false` to return after acceptance or
`--wait-timeout` to change the deadline. A failed apply exits 1 with the
Ready condition's message. A timeout exits 8.

### Pause, resume, wait and delete

`pause NAME` and `resume NAME` change only the paused state. Both require
a schedule and succeed if the job is already in the requested state.
A run due in the last five minutes may start on resume. Older runs stay
skipped. When jobs are switched off, you can still list, pause and delete
jobs. A refused create exits 4.

`wait NAME` waits for Ready. Use `--for deleted` to wait for removal.
The deadline is 30 minutes and `--timeout` sets a different one.

`delete NAME` asks for confirmation and waits for removal. Use `--yes`
for automation, `--wait=false` to return early or `--wait-timeout` to
change the 10-minute deadline.

### Run, inspect and cancel

These commands work with a run-only API key. They call only the run routes.
Starting and cancelling require admin access. Readonly access lets you
list runs and see their results.

```sh
run=$(kupe job run nightly-report --idempotency-key deploy-481)
kupe job runs nightly-report "$run"
```

`run NAME` prints the run ID as soon as the API accepts the request. Use
`--wait` to follow the run and print its result. The default wait of 65
minutes covers the one-hour job limit and five minutes to start. Raise
`--wait-timeout` for longer jobs. A timeout or Ctrl+C stops the wait and
leaves the run going.

Use `--input TEXT` or `--input-file FILE` (`-` for stdin) to pass up to 4096
bytes of UTF-8 text without NUL as `KUPE_RUN_INPUT`. The CLI preserves
the final newline. The job must allow input. Anyone who can read runs can
see the input and result. Keep secrets out of both.

Retry a CI step with the same `--idempotency-key` and input to get the same
run while Kupe keeps it. Kupe keeps ended runs for 24 hours or until they
fall outside the newest 20 for the job. Recreating the job also lets the
same key start a new run. If the start fails without a clear answer, check
`kupe job runs NAME` before retrying.

`runs NAME` lists runs started through Kupe, newest first. Add a run ID
for details. `cancel NAME RUN` asks Kupe to stop that run. Check its state
with `runs NAME RUN`. For scheduled runs, open the job in the console.
To stop a scheduled run, open it in the cluster in the console and delete it.

| Exit | Outcome |
| --- | --- |
| 0 | Accepted, or `Succeeded` with `--wait` |
| 1 | `Failed` or `Cancelled` with `--wait` |
| 2 | Invalid flags or input, or the job refuses input |
| 3 | Sign-in, role or API key scope refusal |
| 4 | Job or run missing, or jobs unavailable |
| 5 | Key reused with different input, run already finished, or job being deleted |
| 6 | Run limit or rate limit |
| 7 | API unreachable, server error or contact lost while waiting |
| 8 | Wait timed out |
| 130 | Interrupted |

## `kupe database` — Databases

`kupe database tag set|remove|clear` edits user tags; see [tag commands](#tag-commands).

Alias: `kupe db`. Manages PostgreSQL databases and their bindings into
cluster namespaces. A database belongs to the tenant, not to a cluster:
deleting a cluster never deletes a database. Applications reach a database
through a **binding**, which delivers a Service named after the database and a
credentials Secret into namespaces of one cluster. The CLI never shows a
password.

Resources (`--cpu`, `--memory`, `--storage`) are **per instance** and are
billed at the standard unit rates: CPU and memory for every hour an instance is
running, storage for every hour its volume is bound. A highly available database
runs two instances, each with the requested resources.

When databases are not enabled on the platform, `list`, `get`,
`wait`, `delete`, `update NAME --deletion-protection=false`,
`binding list/get/delete`, `binding update --remove-namespace` and
`backup list/get/delete` keep working so existing databases, bindings and
manual backups can still be cleaned up. Other
`kupe database` commands, and a `binding update` that adds a namespace, exit
`4` with the API's message, "databases are not available on this platform"
(`404 databases_unavailable`), and a hint that existing databases can still be
cleaned up. This is a platform setting, not an outage, so retrying does not
help.

### `kupe database list`

```
NAME        ENGINE    VERSION  RUNNING  PHASE    HA   AGE
orders-db   postgres  18       18.0     Running  off  3d
users-db    postgres  17       17.6     Running  on   12d
```

`VERSION` is the requested major; `RUNNING` is the full version the platform
reports. `-o wide` adds `CPU`, `MEMORY`, `STORAGE`, `INSTANCES` (ready/desired),
`PROTECTED` (deletion protection), `POOLER` (`on` or `off`) and `BACKUPS` (the backup retention, or
`defaults` while the database keeps the platform defaults). `-o name`, `-o json`, `-o yaml`,
`-o go-template=...` and `--phase` (a client-side filter, e.g. `--phase
degraded`) behave as for clusters.

### `kupe database get NAME`

```
$ kupe db get orders-db
Name:                 orders-db
Engine:               postgres
Version:              18 (running 18.0)
Version Support:      supported until 2030-11-14
Phase:                Running
High Availability:    off
Instances:            1/1
CPU:                  500m
Memory:               1Gi
Storage:              10Gi
Deletion Protection:  on
Pooler:               on: transaction, 1 instance
Backups:              14 days, DailyThenWeekly
Last Backup:          2026-10-12T02:14:07Z (8h ago)
Restore Window:       2026-10-09T11:05:12Z to 2026-10-12T10:13:47Z
Backup Size:          3.2 GiB
Created:              2026-10-09T10:00:00Z (3d ago)
```

`Pooler` is `off`, or `on:` with the pool mode and the number of pooler
instances (`on: transaction, 1 instance`); a kupe-api that predates the pooler
reports none, which reads as `off`. Whether the pooler is serving is the
`PoolerReady` condition (`-o json`).

`Backups` is the retention and schedule the database set; the row shows
`defaults` while the database keeps the platform defaults (7 days, `Daily`).
`Last Backup` is when the newest full backup finished (`never` until the first
one completes), `Restore Window` the oldest and newest points the database can
be restored to, and `Backup Size` the storage every full backup and the WAL
kept take up, manual backups included, in binary units (empty until measured).
The restore window starts about an hour after the oldest usable full backup.
It ends just before a recent commit, which can be 15 minutes or more behind
the latest one. A database with no commits after the window would start has no
window. After a major version upgrade, and on a high-availability database
whenever the standby takes over, the window starts again from the next full
backup, and earlier points can't be restored. The row is empty while there is
no window.

`Version Support` is the end-of-support state and date of the database's
major version; support ends at 00:00 UTC on that date. It reads `supported
until DATE` as for clusters. From 180 days before the date, and from the date
on, it shows the platform's message, which says what to do: upgrade the
database with `kupe database upgrade` where the platform offers major upgrades;
otherwise move the data to a new database. Without a message it reads `ends
DATE` or `ended DATE`. The database keeps running after the date. The row is
left out until the platform records a date. `-o json` and `-o yaml` carry
`status.versionEndOfSupport` and the `VersionEndOfSupport` entry in
`status.conditions`.

Exits `4` if the database doesn't exist.

### `kupe database create NAME`

Create a database and wait for `status.phase=Running` by default.

| Flag | Default | Description |
|------|---------|-------------|
| `--logical-database NAME` | — | Add a PostgreSQL database after the first; repeat for each. Unavailable with restore flags. |
| `--schema [DATABASE.]SCHEMA` | — | Add a schema, to the first database when unqualified; repeat for each. Unavailable with restore flags. |
| `--roles ROLE,...` | — | Declare group roles; no privileges are granted. |
| `--extensions EXTENSION,...` | — | Install PostgreSQL extensions from the platform allowlist. |
| `--engine ENGINE` | `postgres` | Database engine. Only `postgres` is supported. |
| `--version MAJOR` | platform default; the source's with `--from-backup` or `--from` | Engine major version (e.g. `18`). A restore runs the source's major version: leave it out, or give that one. |
| `--cpu QUANTITY` | required | CPU per instance, without a unit (`500m`, `2`, `0.5`). |
| `--memory QUANTITY` | required | Memory per instance, with a unit (`1Gi`, `512Mi`). |
| `--storage QUANTITY` | required; the source's with `--from-backup` or `--from` | Storage per instance, with a unit (`10Gi`). Grows later, never shrinks. A restore needs at least the source's. |
| `--ha` | off | Two instances with a synchronous standby; resources are reserved and billed per instance. |
| `--no-deletion-protection` | off | Create without deletion protection (it is on by default). |
| `--pooler` | off | Connection pooler. Turn this on if your app opens a lot of connections: many pods, serverless functions, or short-lived connections. Small apps with a few steady connections don't need it. You can turn it on or off later. |
| `--pool-mode MODE` | `transaction` (the platform default; not sent when left out) | `transaction` or `session`. Needs `--pooler`. Transaction mode does not keep session state between transactions: `SET`, SQL `PREPARE`, `LISTEN`, session advisory locks and `WITH HOLD` cursors need `session`. |
| `--pooler-instances N` | `1` (the platform default; not sent when left out) | `1` or `2` pooler instances. Needs `--pooler`. |
| `--backup-retention DAYS` | `7` | How far back backups reach, in days. The platform sets the range. |
| `--backup-schedule SCHEDULE` | `Daily` | Full backups kept within the retention: `Daily` keeps one for every day, `DailyThenWeekly` one for each of the last 7 days and one a week before that. |
| `--from-backup BACKUP` | — | Restore the new database from this manual backup. |
| `--from DATABASE` | — | Restore the new database from this database, as it was at `--point-in-time`. |
| `--point-in-time TIME` | the latest point | With `--from`: the moment to restore to, inside the database's restore window, in RFC 3339 (`2026-10-30T09:00:00Z`). |
| `--wait` | `true` | Wait for `status.phase=Running`; with `--pooler`, also until the `PoolerReady` condition is `True`; when logical databases or schemas are requested, also wait until they are ready at the accepted generation. |
| `--wait-timeout DURATION` | `30m` | Give up after this long. Exits `8`. |
| `-o, --output FORMAT` | table | Single-resource formats, as for `cluster create`. |

Platform floors and ceilings are enforced by the API; its message, including
any per-field reasons, is shown as returned. A name longer than the tenant may
use (`400 DATABASE_NAME_TOO_LONG`: at most 44 characters, fewer when the
tenant name is over 12, since the platform derives longer names from it) exits
`2` with the API's message and a hint to choose a shorter name. The plan's
database limit exits `5` with a hint. While
the platform pauses database creation (`400 creation_paused`) the command
exits `7` with the API's message and a hint to retry later. A `Degraded`
phase fails the wait.

A backup flag left out takes the platform default and is not sent. A
`--backup-schedule` other than `Daily` or `DailyThenWeekly` (spelt exactly so)
exits `2` before any request is made. A `--backup-retention` outside the
platform's range (`400 DATABASE_BACKUP_RETENTION_OUT_OF_RANGE`) exits `2` with
the API's message, for example `backup.retention must be between 7 and 35
days`. While the platform does not offer backups, either flag exits `7` with
the API's message, "backups are not available on this platform"
(`400 backups_unavailable`).

A pooler runs in front of the database. Readwrite, readonly and custom
bindings connect through it; owner bindings connect directly. The platform sets
the pool sizes: there is no flag for them. `--pool-mode` or `--pooler-instances`
without `--pooler`, an unknown mode and an instance count outside `1`-`2` exit
`2` before any request is made. `--pooler` prints a note on stderr (so `-o json`
stays clean) saying which bindings connect through the pooler (readwrite,
readonly and custom; owner connects directly) and, unless the mode is
`session`, that transaction mode keeps no session state between transactions. The pooler and
`--roles`, `--extensions` and the logical database flags are sent as one
`postgres` object. While the platform does not offer the pooler,
`--pooler` exits `7` with the API's message, "connection pooling is not
available on this platform" (`400 DATABASE_POOLER_UNAVAILABLE`); the request was
valid, and retrying will not help. A kupe-api that predates the pooler refuses
the field and the CLI shows that message.

```bash
kupe db create orders-db --cpu 500m --memory 1Gi --storage 10Gi
kupe db create orders-db --cpu 500m --memory 1Gi --storage 10Gi --pooler --pool-mode session
```

#### Restoring into a new database

`--from-backup BACKUP` restores the new database from a manual backup (see
[`kupe database backup`](#kupe-database-backup--manual-backups)) instead of
starting it empty: it holds the data as it was when the backup completed. The
database the backup was taken of may have been deleted. `--from DATABASE`
restores it from another database at its latest point, or with
`--point-in-time` at a moment inside its restore window (the `Restore Window`
row of `kupe database get`). The restore window starts about an hour after the
oldest usable full backup. It ends just before a recent commit, which can be
15 minutes or more behind the latest one. A database with no commits after the
window would start has no window. After a major version upgrade, and on a
high-availability database whenever the standby takes over, the window starts
again from the next full backup, and earlier points can't be restored. The
request sends `source` (`backup`, or `database` and `pointInTime`) and no
`version` unless `--version` is given.

The new database runs the source's major version: leave out `--version`, or
give that one. Its storage must be at least the source's. Without `--storage`,
the command reads the source's storage first (the backup's, from
`GET /backups/{backup}`; the database's, from `GET /databases/{name}`), sends
it, and says so on stderr: `Using the source's storage, 10Gi; pass --storage
to give the new database more.` `--cpu` and `--memory` stay required. The
source is unchanged, and the new database counts against your plan's database
limit, with one exception: a tenant holding exactly that limit can restore one
of its databases that still exists, going one over the limit and over the
resource pool by the new database's size. The new database must then be no
larger than the source in CPU, memory, storage, high availability and
connection pooler. Demo and a tenant already over its pool get no exception.
Until one is deleted, no database or cluster can be created or made larger.
When the restore takes the tenant one over its limit, the command says so on
stderr before it starts: `This restore takes you one database over your
plan. ...` The command
waits for `Running` as for any create.

`--from-backup` with `--from`, `--point-in-time` without `--from`, and a
`--point-in-time` that is not RFC 3339 with a zone each exit `2` before any
request is made. A backup that has not recorded its storage yet (not
`Completed`) exits `5` unless `--storage` is given. A source that does not
exist exits `2` with the "list your" hint below, whether the command finds out
while reading its storage or the API refuses the restore.

| Refusal (`code`) | Exit | Hint |
| --- | --- | --- |
| The source does not exist (`restore_source_not_found`, 400) | `2` | `kupe database backup list` or `kupe database list` |
| The backup has not completed, the database has no usable backup yet (latest point; this can take a few minutes after the first backup finishes), or has no restore window yet (`--point-in-time`) (`restore_source_not_ready`, 409) | `5` | check the source with `kupe database backup get` or `kupe database get`; leave out `--point-in-time` for the latest point |
| `--point-in-time` outside the restore window (`restore_point_outside_window`, 400) | `2` | pick a moment inside the `Restore Window`, or leave the flag out |
| `--version` other than the source's major (`restore_version_mismatch`, 400) | `2` | leave out `--version`, or give the source's |
| `--storage` less than the source's (`restore_storage_too_small`, 400) | `2` | leave out `--storage`, or give at least the source's |
| Backups switched off (`backups_unavailable`, 400) | `7` | manual backups can still be listed and deleted |

Each refusal shows the API's message. A platform that cannot restore yet
(`404 backups_unavailable`) and a kupe-api that predates restores (it refuses
the `source` field, or the backup routes when `--from-backup` reads the
backup's storage) exit `7` with "this platform does not offer database
restores yet" and no hint.

```bash
kupe db create orders-db-copy --from-backup orders-db-before-migration --cpu 500m --memory 1Gi
kupe db create orders-db-0900 --from orders-db --point-in-time 2026-10-30T09:00:00Z --cpu 500m --memory 1Gi
```

**Exit codes:** `0` success, `2` missing or malformed flags (no request made),
an API validation error, or a restore source that does not exist or does not
fit, `5` name exists, a tenant or plan refusal
([shared refusals](#refusals-shared-by-clusters-and-databases)) or a restore
source not ready, `7` creation
paused, backups not offered, a 503, or lost contact with kupe-api while waiting, `8` wait timeout,
`130` Ctrl+C while waiting (creation continues), `1` when the database enters
`Degraded` (`database "NAME" entered Degraded state`, hint: `kupe database
get NAME`).

### PostgreSQL roles and extensions

Create with `--roles reporting,auditor --extensions pgcrypto,vector`. These
lists travel under `postgres`; leaving a flag out keeps the default. A
declared role is a group role with no privileges until you grant them.

Update with repeatable `--add-role`, `--remove-role`, `--add-extension` and
`--remove-extension`. The CLI reads the current lists and sends each edited
list in full, preserving the other list. Removing the last entry sends `[]`.
Concurrent changes are read again and recomputed once after a conflict.
Adding a duplicate or removing a missing name keeps the list unchanged;
adding and removing the same name in one command exits `2`. Role and
extension updates wait for the new generation to be ready.

`binding add --role reporting` sends `role: custom`, `roleName: reporting`
and dedicated credentials. Use the declared name; bare `--role custom` is
refused. Declared names use lowercase letters, numbers and underscores,
start with a letter and fit 63 characters. The default binding name uses the
role name with `_` replaced by `-`: `orders-db-prod-report-ro` for
`--role report_ro`. Its default Secret is `orders-db-report-ro`.
`--dedicated` also works with readwrite and readonly; owner stays shared.

A platform whose API rejects `postgres`, `roleName` or `credentials` as an
unknown field is reported as not supporting the setting yet (exit `7`). The
CLI keeps the original refusal and request ID and sends no fallback request.

Refusals keep the API's message: `role_reserved`, `extension_not_allowed`,
`role_not_declared`, `invalid_binding_credentials` and
`dedicated_credentials_irreversible` exit `2`; `role_in_use` and
`credentials_not_dedicated` exit `5`. Dedicated-on and rotation are refused
while databases are switched off; the existing cleanup commands still work.

### `kupe database update NAME`

Change per-instance resources, high availability, deletion protection, the
connection pooler or backup settings. The major version is not changed here; use
`kupe database upgrade`.
While a major upgrade is running, a `--cpu`, `--memory`, `--storage` or
`--high-availability` change is refused with `409 database_upgrade_in_progress`
(exit `5`, hint `kupe db get NAME`). Only the
flags you pass are sent (JSON merge-patch with `If-Match`; a `412` is
retried once, then exits `5`).

| Flag | Description |
|------|-------------|
| `--add-logical-database NAME` | Append a PostgreSQL database; repeat for each. Existing entries are kept. |
| `--add-schema [DATABASE.]SCHEMA` | Append a schema; default the first database. Repeat for each. |
| `--add-role`, `--remove-role` | Edit declared roles; repeat for each name. |
| `--add-extension`, `--remove-extension` | Edit extensions; repeat for each name. Removing the last entry sends an empty list. |
| `--cpu`, `--memory`, `--storage` | New per-instance resources. Storage grows only. |
| `--ha` / `--ha=false` | Turn high availability on or off. |
| `--deletion-protection` / `--deletion-protection=false` | Turn deletion protection on or off. |
| `--pooler` / `--pooler=false` | Turn the connection pooler on or off. Turning it off keeps its mode and instances for the next time. |
| `--pool-mode MODE` | `transaction` or `session`. Changes only the mode. Not with `--pooler=false`. |
| `--pooler-instances N` | `1` or `2` pooler instances. Not with `--pooler=false`. |
| `--backup-retention DAYS` | New backup retention in days. Shortening it deletes the backups that fall outside the new window. |
| `--backup-schedule SCHEDULE` | New backup schedule: `Daily` or `DailyThenWeekly`. |
| `--wait` | Wait until the change is in effect (default `true`). |
| `--wait-timeout DURATION` | Give up after this long (default `30m`). Exits `8`. |
| `-o, --output FORMAT` | Single-resource formats. |

By default the command waits until the change is in effect: the platform has
applied it (`status.observedGeneration` reaches the generation the change
produced) and every instance runs it again (the `Ready` condition is `True`;
the phase stays `Running` while a change rolls out). A database with a single
instance is `Degraded` while that instance restarts for a CPU or memory
change; the wait rides that out, but exits `1` if the database stays
`Degraded` for 5 minutes, and at once if it starts being deleted. `Degraded`
counts only once the platform has applied the change, so a status read from
before the change never fails the wait; a change the platform never applies
ends in exit `8` at `--wait-timeout`. A change to
deletion protection alone is in effect at once (a delete reads it from the
spec) and is not waited on, so turning protection off on a `Degraded` or
never-provisioned database returns at once. Pass `--wait=false` to return as
soon as the change is accepted. A
smaller `--storage` (`400 storage_shrink_unsupported`) exits `2` with the
API's message, for example `storage can only grow: 5Gi is smaller than the
current 10Gi`, and a hint to check the current size with `kupe db get NAME`.
Any other refused change exits `2` with the API's message, which names the
field and the rule it broke.

A pooler change sends only the pooler flags passed, under `postgres.pooler`: a
pooler-only update leaves `postgres.roles`, `extensions` and `databases` out of
the body, and `--pool-mode` alone keeps the pooler's other settings. It is
waited on like any change the platform applies: until the `PoolerReady`
condition is `True` while the pooler is on; turning it off does not wait for
a condition that is gone. Turning the pooler on or off prints a note on stderr:
readwrite, readonly and custom bindings get a new host in each of their
namespaces, and applications pick it up when they re-read the Secret or
restart. The note is left out when the pooler is already in the state asked
for. The refusal for a platform without the pooler is the same as on create
(exit `7`), with the added hint that a pooler already on can still be turned
off; turning a pooler off is accepted either way.

A backup change sends only the backup flags passed; the other setting keeps
its value. It is waited on until the platform has applied it. A
`--backup-schedule` other than `Daily` or `DailyThenWeekly` exits `2` before
any request is made; a `--backup-retention` outside the platform's range
(`400 DATABASE_BACKUP_RETENTION_OUT_OF_RANGE`) exits `2` with the API's
message. While the platform does not offer backups, either flag exits `7`
(`400 backups_unavailable`); while databases are switched off, it exits `4`
like any other change.

**Exit codes (waiting):** `1` when the database stays `Degraded` for 5 minutes
once the change is applied, or starts being deleted, `7` lost contact with kupe-api, `8` on timeout, `130` Ctrl+C
(the change continues).

#### Logical databases

A database instance can hold up to ten PostgreSQL databases, including its first,
and up to 20 declared schemas per PostgreSQL database. They share the instance's
resources and its cap of 20 bound namespaces. They do not consume separate plan
database slots. The platform can publish smaller limits; its refusal is shown
with the API's message.

Logical names start with a lowercase letter, contain only lowercase letters,
numbers and underscores, and have at most 53 characters. PostgreSQL reserves
`all`, `sameuser`, `samerole`, `samegroup`, `replication`, `postgres`, `template0`
and `template1`. Added names also reserve `app` and names starting with prefixes kept for
the platform and PostgreSQL, such as `pg_`; a refused name's message names
the prefix it matched. The first database
keeps its existing identity and does not use those added-name restrictions.
Schema names follow the same character pattern with at most 63 characters;
`public`, `information_schema` and names beginning `pg_` are reserved.

```bash
kupe db create orders-db --cpu 500m --memory 1Gi --storage 10Gi \
  --logical-database analytics --schema sales --schema analytics.reporting
kupe db update orders-db --add-logical-database warehouse \
  --add-schema warehouse.rollups
```

For an ordinary create, the first PostgreSQL name is the instance name with
hyphens replaced by underscores (`orders_db` above). A restore keeps the source's
first name. `--logical-database` and `--schema` cannot be combined with `--from`
or `--from-backup`: restore first, then append with `database update`.
The restore's source and its declared roles and extensions keep their existing
request behaviour.

Updates read the effective list and append to it, repeating the append on a fresh
read after a version conflict. Existing databases and schemas cannot be removed
or renamed. Repeating an existing name leaves it unchanged and prints a note on
stderr. A schema can target a database added in the same command; an unknown
target exits 2 and lists the available names. A platform that does not report the
effective list is refused before a PATCH; requested settings are never dropped.

The wait checks the accepted generation, the Ready condition and each logical
database's state. A failed logical database ends the wait with the platform's
explanation. `database get` adds a `Databases` detail row when there is more than
one entry or any declared schema, showing each name, schemas and phase. JSON and
YAML retain `postgres.databases` and `status.databases`.

```text
Databases:  orders_db (schemas: sales) Ready
            analytics (schemas: reporting) Ready
```

Inside an added database, connect through its owner binding to grant schema and
table privileges to its readwrite and readonly roles and set default privileges
for future objects created by that owner. Ready confirms provisioning and
credential delivery; it does not verify those tenant grants.

### `kupe database upgrade NAME (--version MAJOR | --cancel)`

Move a database to the next PostgreSQL major version in place. Upgrades go
one major at a time. The platform takes a backup first, then stops the
database and moves its data to the new major. The database is offline, and
applications cannot connect to it, until the upgrade finishes.

| Flag | Default | Description |
| --- | --- | --- |
| `--version MAJOR` | none | The major to move to, one above the running one (for example `18`). Required unless `--cancel`. A value that is not a two-digit major exits `2`. |
| `--cancel` | off | Set the version back to the major the database runs. Cannot be combined with `--version`. |
| `--yes`, `-y` | off | Skip the confirmation. Required in non-interactive mode. |
| `--wait` | `true` | Wait until the database runs the new major. |
| `--wait-timeout` | `60m` | Give up waiting after this long. Exits `8`; the upgrade carries on. |
| `-o`, `--output` | `table` | `table`, `json`, `yaml` or `go-template=...`, as `kupe database get`. |

Before it sends anything the command reads the database and asks
`This takes database NAME offline while it upgrades from R to T. Type yes to
confirm:`. Anything but `yes` exits `2` and sends nothing; without `--yes` a
non-interactive run exits `2`. Asking for the major the database already runs
starts no upgrade and asks nothing: it does nothing, or cancels a requested
upgrade, like `--cancel`. A major below the running one exits `2` before any question. `--cancel` never asks.

**Waiting.** The upgrade is done when the phase is `Running`, the operator has
applied the request (`status.observedGeneration` has reached `generation`),
the `Ready` condition is `True` and the major of `status.currentVersion` is
the one asked for. Nothing in the status counts until the operator has applied
the request, so a result left by an earlier attempt cannot end a new wait. The
command prints the database, and on stderr the command that lists the backup
the platform took first (`kupe database backup list NAME`). These are progress,
not an end: the check that is waiting (`UpgradeWaiting`), the backup
(`PreUpgradeBackup`), `Upgrading`, and a highly available database whose
standby is rebuilding after the upgrade (`Running`, `Ready` `False`).

**Ending without the new major.** Once the operator has applied the request:

| Ready reason | Exit | Meaning |
| --- | --- | --- |
| `UpgradeRolledBack` | `1` | The upgrade stopped before it changed any data and the database runs its old major. The hint is `kupe db upgrade NAME --cancel`. |
| `UpgradeFailed` | `1` | The upgrade failed; the platform's message says whether the database still runs its old major. The hints are `kupe database backup list NAME` and `--cancel`. |
| `UpgradeSwitchedOff` | `7` | The platform stopped offering major upgrades after the request. The platform's message is shown. The upgrade is still requested: it may start when major upgrades are switched on again, and the database goes offline then. The hint is `--cancel`, which drops the request. An older platform reports the hold only as `VersionUnsupported` `True` (reason `MajorChangeUnsupported`); the CLI treats that as the hold unless an upgrade is running (phase `Upgrading`, or Ready `False` with `UpgradeWaiting`, `PreUpgradeBackup` or `Upgrading`) or the database already runs the new major. |
| `Degraded` for 5 minutes, any other Ready reason | `1` | Not an upgrade failure (a blocked or unhealthy database). If the upgrade had finished (`UpgradeInProgress` `False`, `UpgradeSucceeded`) the message says the database was upgraded to the target but is not healthy. Otherwise the upgrade is still requested and may start once the database recovers. `Degraded` with `UpgradeWaiting` or `PreUpgradeBackup` is progress. |
| `spec.version` no longer the target | `1` | Another request changed or cancelled the version. |

After a rollback or a failure, the platform leaves the database as it is until
the version is set back with `--cancel`; run the upgrade again after that. A database that starts
being deleted ends the wait with exit `1`. A timeout exits `8` and an
interrupt `130`; the upgrade was requested and carries on.

**Cancel.** `--cancel` (and `--version` with the running major) reads the major of `status.currentVersion` and sets the
version to it, then prints the database without waiting. It cancels an
upgrade that is waiting, taking its backup, rolled back, failed, or held
because the platform switched major upgrades off, and the platform accepts it
whether or not it currently offers upgrades. It exits `2`
when the database is already set to the major it runs ("nothing to cancel") or
does not report a running version yet. The CLI decides as the platform's admission check does, from the
`UpgradeInProgress` condition and that condition's own `observedGeneration`.
A condition that is missing, or older than the latest change, admits the
cancel. A current condition admits it while the upgrade waits or takes its
backup, or after a rollback, a failure or the switched-off hold; the Ready
reasons of those holds count too, because a blocked database (quota, cluster)
rewrites Ready. The CLI exits `2` and sends nothing when the condition is
current and says the upgrade already finished (`False`, `UpgradeSucceeded`,
unless the switched-off hold applies), when it records nothing to cancel, or
when the database has not applied the change the condition was judged for
(try again in a moment). Once the database is offline and moving
its data the platform answers `database_upgrade_in_progress` (exit `5`).

The detail view (`kupe database get NAME`) has an `Upgrade` row while an
upgrade is waiting, running, rolled back, failed or held because the platform
switched major upgrades off: the platform's message.

| API answer | Exit | Hint |
| --- | --- | --- |
| `400 major_upgrade_unavailable`: the platform does not offer major upgrades | `7` | none |
| `409 database_upgrade_not_ready`: the database is not running and healthy, has no recent backup, has no room for another backup, or the version is more than one major up | `5` | `kupe db get NAME` |
| `409 database_upgrade_in_progress` | `5` | `kupe db get NAME`; for `--cancel`, the hint says the upgrade can no longer be cancelled |

The API's own message is shown in each case. Other exit codes are those of
`kupe database update`.

### `kupe database delete NAME`

Delete a database and its data. On a TTY you must type the database
name; `--yes` skips the prompt and is required in non-interactive mode.

Deleting a database removes it and its automatic backups immediately, and they cannot be restored. Manual backups stay until you delete them.

| Flag | Default | Description |
| --- | --- | --- |
| `--yes`, `-y` | off | Skip confirmation. |
| `--wait` | `true` | Wait for the database to be gone (404). |
| `--wait-timeout` | `15m` | Give up after this long. Exits `8`. |

By default the command waits until the database is gone: it is `Terminating`
while its bindings are removed from every cluster namespace and its instances
stop, which can take several minutes. As for clusters, the wait reports
progress on stderr and prints no stdout line once the database is gone.
`--wait=false` returns as soon as the request is accepted, with
`database/NAME delete requested` on stdout; follow it with
`kupe database wait NAME --for deleted`.

```
$ kupe db delete orders-db

Deleting database "orders-db" also removes its Service and credentials Secrets from
every bound cluster namespace.

Deleting a database removes it and its automatic backups immediately, and they cannot be restored. Manual backups stay until you delete them.

This will delete database "orders-db". Type the name to confirm: orders-db
✓ database orders-db deleted (01:42)
```

**Exit codes:** `0` gone (with `--wait=false`: accepted), `2` confirmation
missing or mismatched, `4` not found, `5` on `409 deletion_protected` (hint:
`kupe db update NAME --deletion-protection=false`) or when the database kept
changing while the delete was in flight (hint: retry), `7` lost contact with
kupe-api while waiting, `8` wait timeout, `130` Ctrl+C while waiting (deletion
continues).

### `kupe database rotate-credentials NAME --role owner|readwrite|readonly`

Request a new password for one role: `owner` (schema changes), `readwrite`
(read and write data) or `readonly` (read data), and by default wait until it
is in effect. Each role has its own password, so rotating one leaves the other
two unchanged. Once the rotation is in effect, the current password stops
working and every bound credentials Secret for the role carries the new one;
applications using the old password must restart.
Prompts on TTY (type `yes`); `--yes` is required in non-interactive mode.

| Flag | Default | Description |
| --- | --- | --- |
| `--role` | — | `owner`, `readwrite` or `readonly` (required). Any other value exits `2` before a request is sent. |
| `--yes`, `-y` | off | Skip confirmation. |
| `--wait` | `true` | Wait until the new password is in effect. |
| `--wait-timeout` | `10m` | Give up after this long. Exits `8`. |
| `-o, --output FORMAT` | table | `json`, `yaml` or `go-template=...` print `database`, `role`, `requestedAt`, `pending` and, after a wait, `appliedAt` and `delivered`. |

The rotation is in effect once `status.rotations.ROLE.appliedAt` (in
`kupe database get NAME -o yaml`) equals the `requestedAt` kupe-api returned
for the request and `status.rotations.ROLE.delivered` is `true`: the database
uses the new password and every binding using the role's shared credentials has delivered it to its
credentials Secret in every namespace the binding lists. Dedicated bindings
keep their credentials; use `kupe database binding rotate-credentials` for
them. The wait polls for
exactly that; a kupe-api that does not report `delivered` is taken at
`appliedAt` alone. The values are opaque tokens, compared for equality only.
A later rotation of the same role, requested by someone else, replaces this
one: the wait says so on stderr and waits for the newer rotation instead.
Delivery ends at the binding's Secrets on the platform side; the platform
copies them into your cluster after that, and the wait does not observe the
copy.
Stdout:
`database/NAME ROLE credentials rotated`, or with `--wait=false`
`database/NAME ROLE credentials rotation requested`. A kupe-api that does not
report `status.rotations`, or does not report the role asked for, cannot be
waited on: the command says so on stderr and prints the requested line.

**Exit codes:** `0` rotated (with `--wait=false`: requested), `2` bad
`--role` or confirmation missing, `4` not found, `5` when the database is being
deleted (`409 terminating`), `1` when it starts being deleted while waiting,
`7` lost contact with kupe-api while waiting, `8` the rotation is not in effect
by `--wait-timeout` (the platform keeps applying it; until `appliedAt` matches
the old password still works, and after that some bindings may not carry the
new one yet), `130` Ctrl+C while waiting (the rotation continues). Every hint
points at `status.rotations.ROLE`; `kupe database wait` does not wait for a
rotation.

### `kupe database wait NAME`

As `kupe cluster wait`: `--for running|pending|provisioning|upgrading|degraded|terminating|deleted`
(default `running`), `--timeout` (default `30m`, exit `8`).

### `kupe database binding` — Bind a database into cluster namespaces

`kupe database binding tag set|remove|clear` edits user tags; see [tag commands](#tag-commands).

A binding grants one role of one database to up to 10 namespaces of one
cluster. Each namespace gets a Service named after the database and a
credentials Secret (the same Secret name in every namespace), and a network
path to the database. `binding update` adds or removes namespaces; the
cluster, role and Secret name are fixed. Dedicated credentials can be turned
on with `binding update --dedicated`; they cannot be turned off. Removing a
namespace or a binding removes its Secrets, and the
Service and network path from each namespace no other binding of the database
lists in the same cluster. Dedicated logins are revoked. With shared
credentials, rotate the role afterwards to revoke knowledge of its password.

| Command | Description |
|---------|-------------|
| `kupe db binding add DATABASE --cluster C --namespace NS [--namespace NS2 ...] --role owner\|readwrite\|readonly\|DECLARED [--dedicated] [--logical-database LOGICAL] [--secret-name S] [--name N]` | Create a binding and wait for it to become `Ready` in every namespace (see below). `--namespace` repeats, 1 to 10 times; more exits `2` before a request is sent. `--logical-database` defaults to the first PostgreSQL database. For the first, `--name` defaults to `DATABASE-CLUSTER-ROLE` and the Secret to `DATABASE-ROLE`; added-database defaults include `LOGICAL` (below). Binding names must fit 63 characters. The cluster may not exist yet. |
| `kupe db binding list DATABASE` | One row per namespace of each binding: `NAME`, `CLUSTER`, `NAMESPACE`, `ROLE`, `CREDENTIALS`, `SECRET`, `PHASE`, `AGE`; `-o wide` adds `LOGICAL DATABASE` and the namespace's `ROTATION`, `HOST` and `MESSAGE`. `-o json` and `-o yaml` print the bindings as the API returns them. Exits `4` if the database doesn't exist. |
| `kupe db binding get DATABASE BINDING` | Details including the Secret name and requested/applied/pending rotation state, then a table of its namespaces with each one's phase, rotation progress, in-cluster host and message. A binding of another database exits `4`. |
| `kupe db binding update DATABASE BINDING [--add-namespace NS]... [--remove-namespace NS]... [--dedicated]` | Change the namespaces a binding lists or turn on dedicated credentials and wait until every listed one is `Ready` and every removed one is withdrawn (see below). |
| `kupe db binding rotate-credentials DATABASE BINDING` | Rotate dedicated logins for every listed namespace and wait for delivery; `--yes` in automation. |
| `kupe db binding delete DATABASE BINDING` | Prompts on TTY (type `yes`); `--yes` in non-interactive mode. Asynchronous: stdout is `binding/NAME delete requested`. |

```bash
kupe db binding add orders-db --cluster prod --namespace orders-migrate --role owner
kupe db binding add orders-db --cluster prod --namespace orders-api --namespace orders-worker --role readwrite
kupe db binding add orders-db --cluster prod --namespace orders-reports --role readonly
```

```
$ kupe db binding list orders-db
NAME  CLUSTER  NAMESPACE  ROLE  CREDENTIALS  SECRET  PHASE  AGE
orders-db-prod-owner  prod  orders-migrate  owner  shared  orders-db-owner  Ready  2m
orders-db-prod-readwrite  prod  orders-api  readwrite  shared  orders-db-readwrite  Ready  2m
orders-db-prod-readwrite  prod  orders-worker  readwrite  shared  orders-db-readwrite  Pending  2m
orders-db-prod-readonly  prod  orders-reports  readonly  shared  orders-db-readonly  Ready  1m

$ kupe db binding get orders-db orders-db-prod-readwrite
Name:                orders-db-prod-readwrite
Database:            orders-db
Cluster:             prod
Namespaces:          orders-api, orders-worker
Role:                readwrite
Credentials:         shared
Rotation requested:
Rotation applied:
Rotation pending:
Secret:              orders-db-readwrite
Phase:               Pending
Message:             the database is not yet available in namespace "orders-worker"; retrying
Created:             2026-10-18T10:00:00Z (2m ago)

NAMESPACE      PHASE    ROTATION  HOST                                    MESSAGE
orders-api     Ready              orders-db.orders-api.svc.cluster.local
orders-worker  Pending                                                    the binding could not be reconciled; retrying
```

A namespace's `PHASE` is `Pending` until the platform reports it. `HOST` is
per namespace, as the platform delivered it: while the database's pooler is on,
readwrite, readonly and custom bindings show the pooler host
(`DATABASE--pooler.NAMESPACE.svc.cluster.local`) and owner bindings the direct
host.

`binding add` waits for the binding by default:

| Flag | Default | Description |
|------|---------|-------------|
| `--wait` | `true` | Wait until `status.phase` is `Ready` and every listed namespace is `Ready` in `status.namespaces`. `--wait=false` returns as soon as the request is accepted. |
| `--wait-timeout DURATION` | `5m` | Give up after this long. Exits `8`. |
| `-o, --output FORMAT` | table | Single-resource formats. |

A binding is `Pending` while its database or cluster does not exist yet, is
not running yet or is being deleted. The platform keeps trying, and the binding
becomes `Ready` on its own once both are running. A wait that times out while
the binding is `Pending` exits `8` with the binding's status message, for
example `binding "orders-db-prod-readwrite" is still Pending: the database is
not yet available in namespace "orders-worker"; retrying`, and a hint to check
it with `kupe db binding get`.

A binding is `Failed` when one of its namespaces already has a Service named
after the database, or a Secret of the binding's Secret name, that the
platform did not create. The binding does not replace it. The wait stops at
once and exits `5` with the status message, the namespace and both names;
rename or remove that object and the binding becomes `Ready` on its own, or
delete the binding and add it again with another `--secret-name`. When the
binding also lists namespaces without a clash, the hint also gives the
`binding update --remove-namespace` command that stops binding into the
clashing ones.

```
$ kupe db binding add orders-db --cluster prod --namespace orders-api --role readwrite
Error: binding "orders-db-prod-readwrite" failed: a Secret named "orders-db-readwrite" already exists in namespace "orders-api", not created by the platform; remove it, or bind with another secretName
  namespace orders-api of cluster prod already has a Service "orders-db" or a Secret "orders-db-readwrite" that the platform did not create
  rename or remove that object, and the binding becomes Ready on its own
  or, if the Secret is the clash, choose another Secret name:  kupe database binding delete orders-db orders-db-prod-readwrite --yes
    then add the binding again with --secret-name
  check status:  kupe database binding get orders-db orders-db-prod-readwrite
```

**Exit codes (`binding add`):** `0` `Ready` (or accepted with `--wait=false`),
`2` missing or malformed flags, `4` database not found, `5` name exists or the
binding is `Failed` on a name conflict, `1` `Failed` for any other reason, `7`
lost contact with kupe-api while waiting, `8` wait timeout, `130` Ctrl+C while
waiting (the binding was created).

When the default name is taken, the binding of that role into that cluster
usually exists already: the hint gives the `binding update` command that adds
the namespaces to it, or says to pass `--name` for a second binding.

#### `kupe database binding rotate-credentials DATABASE BINDING`

Rotate only this binding's dedicated logins, one per listed namespace. Other
bindings keep their credentials. Prompts on a TTY; use `--yes` in automation.
The command waits by default for `status.rotation.appliedAt` to match the
opaque request token and for every listed namespace to carry it. It names
namespaces still waiting and follows a newer rotation if one replaces this
request. Copying Secrets into the cluster follows asynchronously; restart
applications to pick them up. No password is returned.

`--wait=false` returns the acknowledgement immediately; `-o json` includes
`database`, `binding`, `requestedAt` and `pending`. `--wait-timeout` defaults
to `10m`. A timeout exits `8`, cancellation exits `130`, and a shared binding
is refused with `409 credentials_not_dedicated` (exit `5`).

```bash
kupe database binding rotate-credentials orders-db orders-db-prod-readwrite --yes
```

#### `kupe database binding update DATABASE BINDING`

Adds and removes namespaces of a binding. The command reads the binding,
edits its namespace list and sends the whole new list (`PATCH` with
`If-Match`); if the binding changed in between (`412`), it reads it again and
retries once. Adding a namespace that is already listed, or removing one that
is not, changes nothing: when nothing changes, no request is sent and stderr
says `binding "NAME" is unchanged: it lists orders-api, orders-worker`.

| Flag | Default | Description |
|------|---------|-------------|
| `--dedicated` | `false` | Give each namespace its own login and password. One-way; explicit `--dedicated=false` exits `2`. Unavailable for owner. Sent together with namespace edits in one PATCH. |
| `--add-namespace NS` | — | Namespace to add; repeatable. Added at the end of the list. |
| `--remove-namespace NS` | — | Namespace to remove; repeatable. |
| `--wait` | `true` | Wait until every listed namespace is `Ready` and every removed one is gone from `status.namespaces`. `--wait=false` returns as soon as the change is accepted. |
| `--wait-timeout DURATION` | `5m` | Give up after this long. Exits `8`. |
| `-o, --output FORMAT` | table | Single-resource formats. |

A binding keeps 1 to 10 namespaces: a change that would leave none (use
`binding delete`) or more than 10 exits `2` before a request is sent. Admission
checks the namespaces added like `binding add` does: a namespace already bound
to the same role in that cluster, a Secret name already used there, or a
database whose bindings would list more than 20 namespaces is refused with the
platform's message. A change that only removes namespaces is never refused by
those checks. While a removed namespace is withdrawn, `binding list` and
`binding get` show it with `PHASE` `Removing`.

```bash
kupe db binding update orders-db orders-db-prod-readwrite --add-namespace orders-worker
kupe db binding update orders-db orders-db-prod-readwrite --remove-namespace orders-worker
```

**Exit codes (`binding update`):** `0` `Ready` in every listed namespace and
every removed one withdrawn (or accepted with `--wait=false`), `2` missing or
contradictory flags, a list that would be empty or over 10, or a change
admission refused, `4` database or binding not found, `5` the binding or its
database is being deleted (`409 terminating`), the binding kept changing
(`412` twice), or a listed namespace is `Failed` on a name conflict, `1`
`Failed` for any other reason, `7` lost contact with kupe-api while waiting,
`8` wait timeout, `130` Ctrl+C while waiting (the change was accepted).

For `binding add`, `--logical-database NAME` selects a PostgreSQL database;
omitting it selects the first, including a restore's source identity. Explicitly
selecting the first has the same default names as omitting the selector. For an
added database, `--name` defaults to `DATABASE-LOGICAL-CLUSTER-ROLE` and the
server's Secret default is `DATABASE-LOGICAL-ROLE`. Underscores in logical names
and custom role names become hyphens. Neither default includes a namespace. A
default binding name over 63 characters exits 2 with a `--name` hint. A taken
added-database binding name is refused with a `--name` hint; a taken Secret
default retains the platform's message with a `--secret-name` hint. The logical
database selector is immutable. Binding detail includes `Logical Database`, and
JSON and YAML retain `logicalDatabase`.

```bash
kupe db binding add orders-db --logical-database analytics --cluster prod \
  --namespace reports --role readonly
```

### `kupe database backup` — Manual backups

A manual backup is kept until you delete it, even after the database is
deleted, and a new database can be restored from it
(`kupe database create NAME --from-backup BACKUP`). Manual backups are deleted
with your account. A database can keep up to 20. Backup names are unique
across the tenant, so `get` and `delete` take the backup name alone.

| Command | Description |
|---------|-------------|
| `kupe db backup create DATABASE [--name NAME]` | Take a manual backup of a running database and wait until it is `Completed` (see below). |
| `kupe db backup list [DATABASE]` | Newest first. Without `DATABASE`, every backup of the tenant; with it, the backups taken of databases with that name. Both include the backups of deleted databases. |
| `kupe db backup get BACKUP` | Details, including the version and storage the database had when the backup was taken. |
| `kupe db backup delete BACKUP` | Prompts on TTY (type `yes`); `--yes` in non-interactive mode. Asynchronous: stdout is `backup/NAME delete requested`. |

`list` takes the list formats (`-o wide`, which shows the same columns,
`-o name`, `-o json`, `-o yaml`, `-o go-template=...`); `get` and `create`
the single-resource formats.
`-o json` and `-o yaml` print the backups as the API returns them.

`backup create` flags:

| Flag | Default | Description |
|------|---------|-------------|
| `--name NAME` | `DATABASE-YYYYMMDD-HHMMSS` | Backup name. Without it, the platform names the backup after the database and the time, in UTC. |
| `--wait` | `true` | Wait until `status.phase` is `Completed`. `--wait=false` returns as soon as the request is accepted. |
| `--wait-timeout DURATION` | `1h` | Give up after this long. Exits `8`. |
| `-o, --output FORMAT` | table | Single-resource formats. |

```
$ kupe db backup create orders-db --name orders-db-before-migration
✓ database backup orders-db-before-migration completed (01:12)
Name:       orders-db-before-migration
Database:   orders-db
Reason:     Manual
Phase:      Completed
Size:       1.5 GiB
Version:    18
Storage:    10Gi
Completed:  2026-10-30T14:17:00Z (1s ago)
Created:    2026-10-30T14:15:48Z (1m ago)

$ kupe db backup list
NAME                        DATABASE            REASON  PHASE      SIZE     COMPLETED  AGE
orders-db-before-migration  orders-db           Manual  Completed  1.5 GiB  2m         3m
users-db-20261029-020000    users-db (deleted)  Manual  Completed  640 MiB  1d         1d
```

`DATABASE` carries `(deleted)` once the database the backup was taken of is
deleted or being deleted (`status.databaseDeleted`). `REASON` is `Manual` for
a backup you took and `PreUpgrade` for one the platform took itself. `SIZE`
is empty until measured; `COMPLETED` is the age of the completion time.
`Version` and `Storage` are the database's when the backup was taken: a
database restored from it runs that version and needs at least that storage.
`Message`, shown only when there is one, is the platform's note while the
backup waits or after it fails.

A `Failed` backup ends the wait at once with exit `1` and the platform's
reason, for example `backup "orders-db-before-migration" failed: ...`, and a
hint to delete it and take another; it cannot be restored from. A backup that
starts being deleted while the command waits (`Deleting`) ends the wait with
exit `1` and `backup "NAME" is being deleted`. A wait that times out says the
backup is still being taken.

Deleting a backup works while the platform has databases or backups switched
off. It can no longer be restored from once deleted; a backup already being
deleted is accepted again.

**Exit codes (`backup create`):** `0` `Completed` (or accepted with
`--wait=false`), `1` the backup `Failed` or is being deleted, `2` an invalid `--name`, `4` the
database does not exist, `5` the name is taken, the database is not running
(`409 database_not_ready`, hint: `kupe database wait DATABASE`) or already
keeps 20 manual backups (`409 backup_limit_reached`, hint: list and delete
one), or a shared refusal (being deleted, tenant refusals), `7` backups
switched off, creation paused, a platform that cannot take manual backups or a
kupe-api that predates them ("this platform does not offer database backups
yet"), or lost contact with kupe-api
while waiting, `8` wait timeout, `130` Ctrl+C while waiting (the backup was
requested). `backup list`, `get` and `delete` exit `4` for a backup that does
not exist (`get`, `delete`), `2` for `delete` without `--yes` in
non-interactive mode, and `7` on a platform that cannot take manual backups or
a kupe-api that predates them.

---

## `kupe registry` — Container registry

`kupe registry tag set|remove|clear` edits user tags; see [tag commands](#tag-commands).

The tenant's private container registry. A tenant has at most one registry
and it is always named `registry`, so no command takes a registry name or a
`--registry` flag. Images live at `registry.kupe.cloud/TENANT/REPOSITORY:TAG`.
The platform creates the registry when the tenant's plan includes one, so
`kupe registry login` is the first step; `kupe registry create` is needed
only after deleting it.

| Command | What it does |
| --- | --- |
| `kupe registry create [--storage-limit 5Gi] [--no-deletion-protection]` | Turn the registry on again after deleting it, and wait until it is `Running`. |
| `kupe registry get`, `kupe registry list` | Show it; `list` is a table of at most one row. |
| `kupe registry update [--storage-limit Q \| --clear-storage-limit] [--deletion-protection=true\|false]` | Change the storage limit or deletion protection. |
| `kupe registry delete [--yes]` | Delete it and every image in it. |
| `kupe registry wait --for ready\|deleted` | Wait for it to be `Running` or gone. |
| `kupe registry connect CLUSTER [--push-namespace NS]... [--secret-name NAME]` | Let every pod of a cluster pull; optionally give namespaces a push Secret. |
| `kupe registry connection list \| get CLUSTER \| update CLUSTER \| rotate CLUSTER` | Inspect connections, change push namespaces, rotate credentials. |
| `kupe registry disconnect CLUSTER [--yes]` | Remove a cluster's connection. |
| `kupe registry repo list \| get REPO \| delete REPO` | Browse and delete repositories (alias `repos`). |
| `kupe registry image list REPO \| get REF \| delete REPO@sha256:…` | Browse and delete images. |
| `kupe registry tag delete REPO:TAG` | Remove a tag; the image stays. |
| `kupe registry token create \| list \| get ID \| revoke ID` | Access tokens for automation; the list also shows login sessions. |
| `kupe registry login [--docker-config DIR] [--no-store -o json]` | Sign Docker in for 12 hours. |
| `kupe registry logout [--docker-config DIR]` | Remove the Docker credential and revoke your login sessions. |

### Refusals

The API's message is the error text; the hint is the next step.

| Refusal (`code`, HTTP status) | Exit | Hint |
| --- | --- | --- |
| No registry (404, `registry "registry" not found`; any 404 from `get`, `update`, `delete`, `wait`) | `4` | `kupe registry create` |
| Registries switched off on the platform (`registries_unavailable`, 404) | `4` | a platform setting, not an outage; an existing registry can still be listed, unprotected and deleted, and its connections removed |
| Deletion protection on (`deletion_protected`, 409) | `5` | `kupe registry update --deletion-protection=false` |
| Already has a registry (`REGISTRY_ALREADY_EXISTS`, 409): the platform created it | `5` | `kupe registry login`, then `kupe registry get` |
| Already has a registry that is still being deleted (`REGISTRY_ALREADY_EXISTS`, 409, "it is being deleted; try again when it is gone") | `5` | `kupe registry get` |
| Cluster to connect does not exist (404, `cluster "CLUSTER" not found`) | `4` | `kupe cluster list` |
| Cluster already connected (`REGISTRY_BINDING_EXISTS`, 409) | `5` | `kupe registry connection get CLUSTER` |
| More than 10 push namespaces in a connection (`REGISTRY_PUSH_NAMESPACES_LIMIT`, 400), storage limit above the plan's (`REGISTRY_STORAGE_LIMIT_ABOVE_PLAN`, 400), expiry out of range (`REGISTRY_TOKEN_EXPIRY_INVALID`, 400) | `2` | — |
| More than 20 push namespaces across the registry's connections (`REGISTRY_PUSH_NAMESPACES_SERVICE_LIMIT`, 400) | `5` | remove one from another connection (`kupe registry connection list`) |
| Creating, updating or deleting the registry, a connection, a repository, an image or a tag, or creating an access token, by a member who is not an admin (403, `admin access required`) | `3` | — |
| Push token by a member who is not an admin (`REGISTRY_TOKEN_PUSH_ADMIN_ONLY`, 403) | `3` | ask a tenant admin to create it |
| Access token limit (`REGISTRY_TOKEN_LIMIT_REACHED`, 409) | `5` | `kupe registry token list --kind token` |
| Login session with an API key (`session_requires_user`, 403) | `3` | `kupe auth login`; for automation, `kupe registry token create` |
| Platform image of a multi-platform image (`image_in_use`, 409) | `5` | delete the multi-platform image that contains it |
| Image or tag the registry refuses to delete (`image_protected`, 409) | `5` | — |
| Registry not provisioned yet (`registry_not_ready`, 409) | `5` | `kupe registry wait --for ready` |
| The registry or the connection is being deleted (`terminating`, 409) | `5` | `kupe registry get` or `kupe registry connection get CLUSTER` |
| The plan includes no registry (`plan_limit_reached`, 400) | `5` | upgrade the plan |
| A repository, image, tag, connection or token that does not exist (404) | `4` | — (the message names it) |

The tenant refusals, creation paused and a 503 are the
[shared refusals](#refusals-shared-by-clusters-and-databases). Against a
kupe-api without registry routes every command gets the API's 404 and exits
`4`.

When the platform switches registries off, `list`, `get`, `wait`, `delete`,
`update --deletion-protection=false`, `connection list/get`, `disconnect`,
a `connection update` that only removes push namespaces, and every
repository, image and tag command keep working, so an existing registry can
be cleaned up. Repository, image and tag commands exit `4`
(`registries_unavailable`) only while kupe-api has no connection to the
registry at all.

### `kupe registry create`

| Flag | Default | Description |
| --- | --- | --- |
| `--storage-limit Q` | the plan's cap | Most the registry may store: a number with `Mi`, `Gi` or `Ti`, more than zero, at most 20 characters. Anything else exits `2` before a request. |
| `--no-deletion-protection` | off | Create without deletion protection. Without the flag no `deletionProtection` is sent and the platform's default, on, applies. |
| `--wait` | `true` | Wait for phase `Running`. |
| `--wait-timeout` | `15m` | Exits `8` after this long. |
| `-o, --output` | table | Single-resource formats. |

After the registry, stderr names its endpoint and the next steps
(`kupe registry login`, `kupe registry connect CLUSTER`).

### `kupe registry get` and `kupe registry list`

```
$ kupe registry get
Name:                 registry
Phase:                Running
Endpoint:             registry.kupe.cloud/acme
Storage:              1.2 GiB of 5.0 GiB
Storage Limit:        plan
Repositories:         2
Deletion Protection:  on
Created:              2026-10-21T10:00:00Z (21h ago)
```

`Storage` is what the registry stores, of the cap in force (`unlimited` on a
plan without one; usage alone until a cap is applied). `Storage Limit` is the
tenant's own limit, or `plan`. `list` shows `NAME`, `PHASE`, `ENDPOINT`,
`STORAGE`, `REPOSITORIES` and `AGE`; `-o wide` adds `PROTECTED` and `LIMIT`.

### `kupe registry update`

Only the flags passed are sent (`PATCH` with `If-Match`; a `412` is retried
once, then exits `5`). `--storage-limit` and `--clear-storage-limit` together,
or no flag at all, exit `2`: `nothing to update: pass at least one of
--storage-limit, --clear-storage-limit, --deletion-protection`.
`--deletion-protection` is sent only when given. The command does not wait:
the change is in effect when it returns.

### `kupe registry delete`

Prints "Deleting a registry deletes every image in it. They cannot be
restored." on stderr, then asks for the name to be typed (`registry`);
`--yes` skips both and is required in non-interactive mode. Deletion
protection is on by default and the command never turns it off: a protected
registry exits `5` with the hint
`kupe registry update --deletion-protection=false`. By default the command
waits until the registry is gone (`--wait-timeout`, default `15m`);
`--wait=false` prints `registry/registry delete requested`.

### `kupe registry wait`

`--for ready` (default; phase `Running`), `deleted`, `pending`,
`provisioning`, `degraded` or `terminating`; `--timeout` (default `30m`, exit
`8`). Prints `registry/registry running` or `registry/registry deleted`.

### `kupe registry connect CLUSTER`

Connects a cluster: every pod in it can pull from the registry with no
`imagePullSecret` of its own; the pull credential never enters the cluster.
`--push-namespace NS` (repeatable, up to 10) also gives the namespace a
Secret, named `--secret-name` (default `kupe-registry-push`, never
`kupe-registry-pull`, fixed once connected), that can pull from and push to
every repository in the registry, including replacing existing tags. Cluster and namespace names are checked
first (DNS labels; no `kube-*` or `argocd`; no repeats; at most 10), exit `2`;
kupe-api decides.

By default the command waits until the connection is `Ready`
(`--wait-timeout`, default `5m`), then prints on stderr:

```
Workloads in prod can now pull from registry.kupe.cloud/acme. Pods that were running before this connection was made keep their old settings: restart them to pull from the registry, for example "kubectl rollout restart deployment -n NAMESPACE NAME".
Each push namespace has a Secret named kupe-registry-push that can pull from and push to every repository in your registry, including replacing existing tags.
```

The second line appears only with push namespaces. The cluster must already
exist in your tenant: a missing one exits `4` with the hint `kupe cluster
list`. A wait that times out exits `8` with the connection's message. A connection is `Failed` when a push
namespace already has a Secret of that name the platform did not create (exit
`5` with what to change), or when the registry has more than 20 push
namespaces (exit `1` with the connection's message).

### `kupe registry connection`

`kupe registry connection tag set|remove|clear` edits user tags; see [tag commands](#tag-commands).

| Command | Description |
| --- | --- |
| `connection list` | `CLUSTER`, `PHASE`, `PUSH-NAMESPACES`, `PULL-USERNAME`, `ROTATION` (`pending` while a rotation is applied), `AGE`; `-o wide` adds `PUSH-SECRET`, `PUSH-USERNAME`, `MESSAGE`. |
| `connection get CLUSTER` | The fields, then a table of push namespaces with each one's phase; a namespace being withdrawn shows `Removing`. |
| `connection update CLUSTER` | `--push-namespace NS`... replaces the list; `--add-push-namespace` / `--remove-push-namespace` edit it; `--clear-push-namespaces` sends `[]` (pull only). The modes do not mix (exit `2`). Read, edit and `PATCH` with `If-Match`, one retry on `412`. A change that would list more than 10, or a reserved namespace, exits `2` before the `PATCH`; no change sends nothing and says so on stderr. Waits until every listed namespace is `Ready` and every removed one withdrawn. |
| `connection rotate CLUSTER` | Prompts (type `yes`; `--yes` in non-interactive mode), requests new pull and push credentials and waits (`--wait-timeout`, default `10m`) until `status.rotation.appliedAt` equals the `requestedAt` returned. A newer rotation requested meanwhile replaces it, and the wait follows that one. Stdout: `connection/CLUSTER credentials rotated`, or `... rotation requested` with `--wait=false`; `-o json` prints `cluster`, `requestedAt`, `appliedAt`, `pending`. |

```
$ kupe registry connection list
CLUSTER  PHASE    PUSH-NAMESPACES  PULL-USERNAME           ROTATION  AGE
prod     Ready    ci               kupe+acme+pull-prod     none      3d
staging  Pending  none             kupe+acme+pull-staging  none      2m
```

### `kupe registry disconnect CLUSTER`

Prints "Pods in CLUSTER that restart after this cannot pull images from your
registry." and asks for `yes` (`--yes` skips both). Asynchronous: stdout is
`connection/CLUSTER delete requested`.

### `kupe registry repo`, `image` and `tag`

`REPO` is a repository name (`team-a/api`); an image `REF` is
`REPO:TAG`, `REPO@sha256:DIGEST` or both. The reference you push to,
`registry.kupe.cloud/TENANT/REPO:TAG`, is accepted too: a first segment with a
`.` or `:` followed by at least two more is taken as the host, and the tenant
after it must be the context's (another tenant's exits `2`). Upper-case
repository names, a bare `REPO` where an image is needed, and malformed
digests or tags exit `2` before a request. A repository is sent as one path
segment (`team-a%2Fapi`).

| Command | Description |
| --- | --- |
| `repo list [--search S] [--page N] [--page-size N] [--all]` | `REPOSITORY`, `IMAGES`, `PULLS`, `UPDATED`; wide adds `PULL-REFERENCE`, `CREATED`. 25 a page (at most 100); `--all` follows every page at 100. A table showing part of the list says on stderr how to see the rest. `IMAGES` counts each platform image of a multi-platform image as well as the multi-platform image. |
| `repo get REPO` | The repository and its pull reference. |
| `repo delete REPO` | Prints "Deleting a repository deletes every image and tag in it.", asks for the repository name to be typed (`--yes` skips). Stdout: `repository/REPO deleted`. |
| `image list REPO [--tagged \| --untagged] [--page N] [--page-size N] [--all]` | `DIGEST` (`sha256:` and 12 hex), `TAGS` (`untagged` when none), `SIZE` (binary units), `PLATFORMS`, `PUSHED`; wide adds `TYPE`, `LAST-PULLED`, `FULL-DIGEST`. `-o json` carries full digests. |
| `image get REF` | Digest, type, tags, size, platforms, and the references to pull by digest and by tag. |
| `image delete REPO@sha256:DIGEST` | By digest only: a tag exits `2` with `delete an image by digest; to remove a tag use "kupe registry tag delete REPO:TAG"`. Asks for `yes` (`--yes` skips). Stdout: `image/REPO@DIGEST deleted`. |
| `tag delete REPO:TAG` | Removes the tag; the image and its other tags stay. Asks for `yes`. Stdout: `tag/REPO:TAG deleted`. |

```
$ kupe registry image list team-a/api
DIGEST               TAGS      SIZE      PLATFORMS                 PUSHED
sha256:4f8c0d0e4b1f  v1        46.0 MiB  linux/amd64, linux/arm64  2h
sha256:bbbbbbbbbbbb  untagged  45.7 MiB  linux/amd64               9d
```

### `kupe registry token`

| Command | Description |
| --- | --- |
| `token create --name N --access pull\|push [--expires-in-days D]` | Creates an access token (admins only; push includes pull). `--expires-in-days` is 1 to 365 and sent only when given (the platform's default is 90); 0, 366 and other values outside the range exit `2`. Waits until the platform has issued the token (`--wait-timeout`, default `1m`), then prints its secret; a token not issued in time is revoked and the command exits `7`. |
| `token list [--kind token\|session\|all]` | `ID`, `NAME`, `KIND`, `ACCESS`, `CREATED-BY`, `EXPIRES`, `LAST-USED`; wide adds `PHASE`, `USERNAME`, `AGE`. Never a secret. |
| `token get ID` | One token or session. |
| `token revoke ID` | Asks for `yes` (`--yes` skips). Stdout: `token/ID revoked`. |

`token create` writes the secret (`kupecr_…`) alone to stdout, so
`TOKEN=$(kupe registry token create --name ci --access pull)` works. On a TTY,
stderr adds the ID, username, access, expiry and the command that signs
Docker in with it:

```
printf '%s' "$TOKEN" | docker login registry.kupe.cloud --username 'kupe+acme+tok-0123456789abcdef' --password-stdin
```

The username is always single-quoted and the secret is never part of the
command. `-o json` prints `id`, `name`, `access`, `username`, `registry`,
`secret`, `createdBy`, `createdAt`, `expiresAt` and `phase`.

### `kupe registry login`

1. Asks kupe-api for a login session: 12 hours, push for admins and pull for
   read-only members. A context signed in with an API key gets
   `session_requires_user` and exits `3` (hint: `kupe auth login`, or an access
   token for automation).
2. Waits until the platform has issued it (up to a minute) and uses the
   username it was issued under. Not issued in time: the session is revoked
   and the command exits `7`.
3. Stores the credential as `docker login` would. The Docker config is
   `--docker-config DIR/config.json`, else `$DOCKER_CONFIG/config.json`, else
   `~/.docker/config.json`. The helper is `credHelpers[HOST]`, else
   `credsStore`, else none; HOST is the registry's host, read from the
   registry first, as `logout` does. A helper (`docker-credential-NAME`, looked up on
   `PATH`, run without a shell, the secret on stdin) stores it, and the
   config's entry for the host is emptied; with no helper the config's `auths`
   entry holds it in base64, the file is written atomically at `0600` (never
   wider than it was), and stderr warns that it is unencrypted. Every other key
   of the config is kept. A helper name that is not letters, digits, `.`, `_`
   and `-` exits `2`; a helper not on `PATH` exits `1` naming it and the config
   key that chose it; both are checked before the session is requested. A
   helper's error output is shown with the secret replaced by `***`.
4. Prints on stderr: `Logged in to registry.kupe.cloud`. The session lasts 12
   hours; run `kupe registry login` again after it expires.

`--no-store -o json` prints `{"server", "username", "password", "expiresAt"}`
on stdout and stores nothing, for Podman, Buildah or a CI wrapper. `--no-store`
without `-o json`, or `-o json` without `--no-store`, exits `2`.

### `kupe registry logout`

Removes the credential for the registry host as `docker logout` would (the
helper's `erase`, and the config's `auths` entry), then revokes your own live
login sessions, on every machine. Access tokens are not touched. A session
that cannot be revoked is a warning on stderr; it still expires on its own.
A context with no signed-in user (an API key) revokes none and says so.

---

## `kupe member` — Tenant member management

Tenant members are email-identified users with a role (`admin` or `readonly`).
API access and the console's tenant pages change within a minute. Access to
a cluster keeps working until the token in use expires: up to 8 hours for a
console session or a signed-in kubeconfig. Cluster access tokens belong to
the tenant and keep working after a member leaves; list and revoke them
with "kupe cluster access-tokens".

### `kupe member list`

```
EMAIL              ROLE
alice@acme.com     admin
bob@acme.com       readonly
```

### `kupe member add EMAIL`

Add a user to the current tenant.

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `--role ROLE` | `readonly` | `admin` or `readonly`. |

### `kupe member update EMAIL`

Change a member's role. `--role` is required.

### `kupe member remove EMAIL`

Remove a user from the tenant. Prompts on TTY; requires `--yes` on non-TTY.
API access and the console's tenant pages end within a minute. Access to a
cluster keeps working until the token in use expires: up to 8 hours for a
console session or a signed-in kubeconfig. Cluster access tokens belong to
the tenant and keep working after a member leaves; list and revoke them
with "kupe cluster access-tokens".

---

## `kupe tenant` — Inspect or delete the current tenant

`kupe tenant get` surfaces the full tenant record — plan, phase, resource pool,
current-period usage, and member list — for the context in play. Use it when
you need more than the thin identity check that `kupe auth whoami` provides.
`kupe tenant delete` is the owner-only, typed-name deletion.

Other writes (rename, plan change, member changes) are not yet exposed; use
`kupe member` for membership edits, and the web console for the rest. A future
`kupe tenant update` may land once the operator stabilises PATCH ergonomics.

### `kupe tenant get`

```
$ kupe tenant get
Name:             acme
Display Name:     Acme Corp
Contact Email:    billing@acme.com
Plan:             pro
Phase:            Active
Cluster Count:    3
Pool:             CPU=8 MEM=32 STORAGE=200
Allocated:        CPU=4 MEM=16 STORAGE=100
Period:           2026-04-01 → 2026-05-01
Members:          2
Created:          2026-03-01T10:00:00Z (50d ago)
```

With `-o json` or `-o yaml`, the tenant object is emitted including the nested
`status.currentUsage.compute` and `status.currentUsage.observability` usage
quantities — use `jq .status.currentUsage` to extract just the usage — and the
`overage` switches (`clusters`, `databases`, `registry`, `logs`, `metrics`):
which services may grow past what the plan covers, until the spend cap is
reached. The cap refuses new resources and growth; it is not a limit on the
bill. `registry` covers pushes past the plan's included storage. The spend cap
is an amount and is not shown; overage is changed on the console's Billing page. No output
format shows an amount.

Backed by `GET /api/v1/tenants/{tenant}`. Exits `4` if the tenant (i.e. the
current context's tenant) no longer exists on the server, `3` on invalid
credentials.

### `kupe tenant delete --confirm NAME`

Permanently delete the current context's tenant. Only the tenant **owner**
(`Contact Email` in `kupe tenant get`) may do this, and only with an OIDC
login — the CLI refuses API-key contexts and `kupe_…` tokens up front (exit
`3`) because the API would reject them with `403 owner_required` anyway.

There is no interactive prompt: `--confirm` must equal the current context's
tenant name (mismatch or missing → exit `2`, no request made).

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `--confirm NAME` | required | Tenant name, typed out. Must equal the context's tenant. |
| `--cascade` | off | Delete every cluster in the tenant first, then the registry with every image in it (the API turns its deletion protection off). Without it a tenant that still has clusters or a registry is refused (`409 clusters_exist`, `409 registries_exist`). The clusters that will go are listed on stderr (from `GET /clusters`) before the request, and the registry with its image count and stored size (from `GET /registries`). Deletion stops at the first step that fails, such as a cluster an app environment still uses, and what was deleted before it stays deleted, so delete apps first; run the command again to finish. `--cascade` never deletes jobs or databases. |
| `--wait` | off | Poll `GET /api/v1/tenants/{tenant}` until it returns `404`. |
| `--wait-timeout DURATION` | `30m` | Give up waiting after this long. Exits `8`. |

Manual database backups do not block deletion: they are deleted with the
tenant and cannot be restored afterwards. Before the request, the command
lists them on stderr (from `GET /backups`), with or without `--cascade`, as
`NAME (DATABASE, completed TIME, SIZE)`; a backup not yet completed shows its
phase instead of the time. If the list cannot be read, the warning says every
manual backup is deleted and that the list could not be read, and the delete
goes ahead. A platform without manual backups lists nothing.

```bash
$ kupe tenant delete --confirm acme --cascade

Deleting tenant "acme" will:
  - Remove every member's access, all API keys, and all managed secrets.
  - Issue a final invoice for any outstanding usage.
  - Delete 2 cluster(s), including every workload and volume inside them:
      prod (Running)
      staging (Running)
  - Stop at the first cluster an app environment still uses. Clusters deleted before it stay deleted, so delete your apps first (kupe app list).
  - Leave jobs and databases in place. Delete them before deleting the tenant.
  - Delete the registry and every image in it (12 images, 1.5 GiB), which cannot be restored afterwards.
  - Delete 1 manual database backup(s), which cannot be restored afterwards:
      orders-db-before-migration (orders-db, completed 2026-10-30T14:17:00Z, 1.5 GiB)

tenant/acme terminating
```

A tenant that still has jobs is refused with or without `--cascade`
(`409 jobs_exist`). Use `kupe job list` and `kupe job delete NAME` first.
A tenant that still has databases is refused with or without `--cascade`
(`409 databases_exist`). Delete each database first: `kupe db list`, then
`kupe db update NAME --deletion-protection=false` and `kupe db delete NAME`.
A tenant that still has a registry is refused without `--cascade`
(`409 registries_exist`). Pass `--cascade` to delete it with every image in
it, or delete it first: `kupe registry update --deletion-protection=false`,
then `kupe registry delete`. With `--cascade`, the registry line shows its
image count and stored size once the platform has measured them; if the
registry cannot be read, the warning says it is deleted, if there is one,
and the delete goes ahead.

The warning block goes to stderr; `tenant/<name> terminating` is the only
stdout line. Deletion is asynchronous — the API answers `202` and
`kupe tenant get` shows `Phase: Terminating` until the tenant is gone (then
exits `4`). A tenant that was ever billed is held for its final invoice, which
can take up to 72 hours, so `--wait` is usually only useful with a generous
`--wait-timeout`.

**Exit codes:** `0` accepted (with `--wait`: gone), `2` missing/mismatched
`--confirm` (or `400` from the API), `3` API-key context or `403 owner_required`,
`4` tenant not found, `5` on `409 clusters_exist` (hint: `--cascade`),
`409 jobs_exist` (hint: delete each job first),
`409 databases_exist` (hint: delete each database first),
`409 registries_exist` (hint: `--cascade`, or delete the registry first) or
`409 already_terminating`, `6` on `429` (one request per minute), `8` `--wait`
timeout, `130` Ctrl+C while waiting (deletion continues server-side).

Backed by `DELETE /api/v1/tenants/{tenant}` with body
`{"confirm": "<name>", "cascade": <bool>}`.

---

## `kupe user` — Your own account

Self-service operations on the logged-in user. These go to the **signup
service** (`https://signup.kupe.cloud`, per-context `signupUrl`, env
`KUPE_SIGNUP_URL`), not kupe-api, and require an OIDC login: an API key
identifies a tenant, not a person.

### `kupe user delete --confirm EMAIL`

Permanently erase your Kupe user: your sign-in account (sessions and tokens
with it) and your Grafana user. Idempotent server-side; cannot be undone.

Preconditions the CLI checks before calling out:

- The current context (or `--token`/`KUPE_API_TOKEN`) is an OIDC login —
  API-key contexts and `kupe_…` tokens exit `3`.
- `--confirm` equals the logged-in email recorded at login (`kupe auth
  whoami` → `User:`), compared case-insensitively; mismatch exits `2`. When
  the email is not known locally (token supplied via env/flag) the CLI says
  so and lets the service verify it against the token.

The service additionally requires that you belong to **no** tenant, and that
the login is recent (`auth_time` within 10 minutes).

**Flags:**

| Flag | Description |
|------|-------------|
| `--confirm EMAIL` | Your email address, typed out (required). |

```bash
$ kupe user delete --confirm billy@acme.com

Deleting user "billy@acme.com" will:
  - Permanently remove the account, its sessions and tokens, and its Grafana user.
  - Log this CLI out of the current context.

Logged out of "acme".
user/billy@acme.com deleted
```

On `204` the CLI removes the stored credentials for the current context
(the `kupe auth logout` equivalent; the context entry itself is kept) and
prints the single stdout line `user/<email> deleted`. A failed request never
touches stored credentials.

**Exit codes:** `0` deleted, `2` missing/mismatched `--confirm` (or `400`
from the service), `3` API-key auth or `403` (not an OIDC token, stale
login, refused identity — re-run `kupe auth login` and retry within 10
minutes), `5` on `409 tenant_memberships` — the message lists the tenants to
delete (`kupe tenant delete`) or be removed from (`kupe member remove`)
first, `6` on `429` (one request per minute).

Backed by the signup service's `DELETE /users/me` with body
`{"confirm": "<email>"}` and the OIDC bearer token.

---

## `kupe invoice` — Billing history

Read-only access to invoices. Billing is in arrears: a period's usage lands
on one invoice once the period closes.
Invoice names are server-controlled, usually `<tenant>-<YYYYMMDD>` for the
period start, but variants exist: final invoices issued on
cancellation/deletion carry a `-final` suffix, and a timestamp-suffixed
form (`<tenant>-<YYYYMMDD-HHMMSS>`) is used when two periods start on the
same date. Always list invoices rather than constructing names — run
`kupe invoice list` before `kupe invoice get`.

No output format shows an amount: no totals, tax or credits.

### `kupe invoice list`

```
$ kupe invoice list
NAME            PHASE  ISSUED
acme-20260301   Paid   2026-04-01T00:00:00Z
acme-20260201   Paid   2026-03-01T00:00:00Z
```

`-o wide` adds the `START` and `END` billing-period dates.

### `kupe invoice get NAME`

```
$ kupe invoice get acme-20260301
Name:          acme-20260301
Phase:         Paid
Issued:        2026-04-01T00:00:00Z
Period Start:  2026-03-01T00:00:00Z
Period End:    2026-04-01T00:00:00Z
Billed Until:  2026-04-01T00:00:00Z
Line Items:    12 (use -o json for details)
```

Line items (per-resource usage rows with `description`, `cluster`,
`resourceType` and `quantity`) are only meaningfully rendered as structured
output — `-o json` or `-o yaml`. They carry no amount.

```bash
kupe invoice get acme-20260301 -o json | jq '.status.lineItems[] | {resourceType, quantity}'
```

Backed by `GET /api/v1/tenants/{tenant}/invoices[/{name}]`. `kupe invoice
get` exits `4` if the name has no invoice.

---

## `kupe plan` — Plan catalog

Plans are the platform tiers. The endpoint is unauthenticated on the
server (`/api/v1/plans`, not under `/tenants`), but the CLI still routes
through the current context for URL/TLS consistency — no token is required
for the request itself.

### `kupe plan list`

```
$ kupe plan list
NAME     DISPLAY  MAX-CLUSTERS  MAX-DATABASES  MAX-JOBS  MAX-REGISTRY-STORAGE  POOL
starter  Starter  2             1              10        -                     -
pro      Pro      5             5              50        5Gi                   CPU=8 MEM=32 STORAGE=200
```

`-o wide` adds `METRICS-SERIES` and `LOG-GB` from the observability pool.

`0` under `MAX-CLUSTERS`, `MAX-DATABASES`, `MAX-JOBS` or `MAX-REGISTRY-STORAGE` means
the plan sets no limit. `-` under `MAX-DATABASES` means the server did not
report a database limit for the plan; json and yaml output leave the field
out in that case. `MAX-JOBS` shows the plan's job limit or `-` when the server omits it.
`MAX-REGISTRY-STORAGE` is the most a tenant's registry may
store, in binary units (`5Gi`); `-` there means the server reported no
registry allowance (the plan includes no registry), and json and yaml output
leave `registry` out.

### `kupe plan get NAME`

```
$ kupe plan get pro
Name:                  pro
Display Name:          Pro
Max Clusters:          5
Max Databases:         5
Max Jobs:              50
Max Registry Storage:  5Gi
Resource Pool:         CPU=8 MEM=32 STORAGE=200
Active Series:         50000
Log Ingest (GB):       50
Retention (days):      90
Max Receivers:         10
```

With `-o json` or `-o yaml`, the fields shown above under the API's names
(the registry cap is `registry.maxStorage`); a field the CLI does not read is
left out. No output format shows a plan fee or any other amount. Exits `4`
on an unknown plan name.

Useful in onboarding scripts (`kupe plan list -o name`) and CI smoke tests
(verify a plan exists before referencing it in a cluster-create call).

---

## Deferred beyond v1

These commands are not in v1 and will land in later phases:

- `kupe tenant update` — tenant PATCH (display name, contact email, plan
  change). Waiting on operator stabilising the PATCH contract; in the
  meantime the web console handles writes.
- `kupe alertmanager ...` — per-tenant alertmanager config (receivers,
  routes, global, templates). The API is live at
  `/api/v1/tenants/{tenant}/alertmanager/*` and the Terraform provider
  already covers it; the CLI mapping is planned for a later phase as a
  dedicated noun with subcommands:
  ```
  kupe alertmanager config get|set
  kupe alertmanager receiver list|get|set|delete
  kupe alertmanager route   list|get|set|delete
  kupe alertmanager global  get|set
  ```
  Design work here needs to settle on how receivers (raw YAML fragments)
  are piped in or templated — likely `--from-file=-` reading stdin, matching
  `kubectl create configmap`.
- `kupe tui` — k9s-like interactive view. See [tui.md](./tui.md).

## Resource tags

### Tag filters on resource lists

`--tag key` (presence) and `--tag key=value` (exact value) are repeatable on
`cluster list`, `database list`, `job list`, `registry list`, `app list`, `app env list`,
`secret list`, `database binding list NAME` and `registry connection list`.
Each predicate is passed to the API unchanged, including commas and additional
`=` characters in values. Up to ten predicates combine with AND and match
case-sensitive user or platform tags. `--phase` can be combined on lists that
support it. See [output.md](./output.md#resource-tag-output) for tag display and
[the tag inspection runbook](../runbooks/resource-tags.md) for troubleshooting.

### Tag commands

All eight kinds share the same verbs and accept `-o` for the updated resource,
including its `Tags:` row in the default detail view:

| Group | Resource arguments | Example |
| --- | --- | --- |
| `kupe cluster tag` | `NAME` | `kupe cluster tag set web --tag team=payments --tag cost-centre=` |
| `kupe database tag` | `NAME` | `kupe database tag remove orders team` |
| `kupe job tag` | `NAME` | `kupe job tag set nightly-report --tag team=data` |
| `kupe registry tag` | None (the tenant's single registry) | `kupe registry tag clear` |
| `kupe app tag` | `NAME` | `kupe app tag set shop --tag team=payments` |
| `kupe app env tag` | `APP ENV` | `kupe app env tag set shop prod --tag team=payments` |
| `kupe secret tag` | `NAME` | `kupe secret tag remove credentials team` |
| `kupe database binding tag` | `DATABASE NAME` | `kupe database binding tag clear orders orders-web-owner` |
| `kupe registry connection tag` | `CLUSTER` | `kupe registry connection tag set web --tag team=payments` |

- `set RESOURCE --tag key=value [--tag key=value ...]` merges the supplied pairs
  into the current user map. At least one `--tag` is required. Empty values are
  valid; commas and extra `=` characters are literal. Duplicate flag keys and
  assignments missing `=` are misuse (exit `2`). Keys are case-sensitive and
  neither keys nor values are trimmed.
- `remove RESOURCE KEY [KEY ...]` deletes the named user keys. If any key is
  absent, the whole edit is refused with exit `4`, for example
  `cluster "web" has no tag "team"` or `registry has no tag "team"`.
- `clear RESOURCE` clears all user tags. On the wire this is `"tags":{}`; the
  API removes the stored user-tag annotation.

Each edit reads the current map and sends only its replacement with the current
ETag. A concurrent change (412) causes one re-read and retry; a second conflict
exits `5` with `concurrent update contention; retry`. An unchanged result sends
no PATCH, renders the current item, and writes
`Tags unchanged: nothing to update.` to stderr.

Only user tags can be edited. Platform tags (`app` and `environment`) are shown
separately and never included in tag writes. App-owned secret copies and database
bindings refuse tag edits with the API's message verbatim; tag their app
environment instead. Tag edits require the existing manage permission (tenant
admin); readonly keys may view and filter. Tags grant no permissions and never
trigger deployment or restart. Admission remains authoritative for validation.

`kupe registry tag delete REPOSITORY:TAG` continues to remove an **image tag**;
`set`, `remove` and `clear` edit the registry resource's **user tags**.

### Tags on create

`--tag key=value` repeats on each of these create operations. Its help is
`Tag to set on the new <noun>: key=value; repeat for more`.

| Command | Noun |
| --- | --- |
| `kupe cluster create NAME` | cluster |
| `kupe database create NAME` | database |
| `kupe job create NAME` | job |
| `kupe registry create` | registry |
| `kupe app create NAME` | app |
| `kupe app env create APP ENV` | app environment |
| `kupe secret create NAME` | secret |
| `kupe database binding add DATABASE` | database binding |
| `kupe registry connect CLUSTER` | cluster connection |

For example, `kupe secret create credentials --path apps/shop --wait=false
--tag team=payments --tag cost-centre=` creates a definition with two user tags.
Malformed assignments fail with exit `2` before any API request.

On app environment create, file `tags` are merged with the flag pairs; flags win
on the same key and other file tags stay. `app env update` never writes tags,
even when its environment file contains them; use `app env tag` to edit tags.
`app deploy` has no `--tag` flag.
