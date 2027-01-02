---
title: "Output & Rendering"
description: "Output formats, TTY detection, color and spinner gating, and rich long-op rendering in the kupe CLI"
owner: platform-team
lastReviewed: "2026-04-20"
sidebar:
  order: 6
---

Output is the CLI's public interface. This doc specifies the formats supported, the rules that govern rich terminal affordances (colors, spinners, progress), and the stdout/stderr contract that makes the CLI safe to script.

## Output formats

List/get-style commands that expose `-o` / `--output` accept these values:

| Format | Purpose | TTY default | Notes |
|--------|---------|-------------|-------|
| `table` | Human-readable columns | Yes | Default for `list` and `get`. |
| `wide` | `table` + extra columns | No | Useful info that's noisy in the normal table. |
| `json` | `encoding/json` indent=2 | No | Stable field order per resource. |
| `yaml` | `yaml.v3` marshal | No | Same schema as `json`. |
| `name` | Bare resource names, one per line | No | Pipe-friendly: `kupe cluster list -o name \| xargs …`. |
| `go-template=...` | Go `text/template` | No | e.g., `-o go-template='{{.Status.Phase}}'`. |

The file-based variant kubectl supports (`go-template-file=PATH`) is not wired
to the `-o` flag. Pass the template inline for now.

`-o jsonpath=...` and `-o jsonpath-file=...` are not supported. The CLI refuses
them with exit code 2 before the command changes anything (for `kupe apikey create`, before the key is
created); use `-o go-template=...` or pipe `-o json` to `jq`.

Toggle commands such as `kupe version`, `kupe auth whoami`, `kupe apikey create`,
`kupe registry token create` and `kupe cluster access-tokens create` accept only
`text` (default) and `json`.
`kupe registry login` accepts only `json`, and only with `--no-store`.

### Format stability guarantee

`json`, `yaml`, and `name` output schemas are **part of the CLI's public
interface**. Breaking field renames require a major version bump. New fields
can be added in minor versions (additive only).

`table`, `wide`, `go-template`, and error text are **not** guaranteed across
minor versions. Scripts should rely on `json`.

## Printer implementation

`internal/printer/` is hand-written — the earlier plan called for importing
`k8s.io/cli-runtime/pkg/genericclioptions.PrintFlags`, but that library
expects `runtime.Object` types (DeepCopy, GVK tracking). Our resource types
are plain Go structs, so we shipped a thin in-house dispatcher instead:

- `printer.Parse` / `printer.MustParse` — turns a `-o` string into a
  `*Format` (MustParse wraps errors as `cli.MisuseError`).
- `printer.RenderList[T]` / `printer.RenderOne[T]` — generic helpers every
  command uses. One place to add a new `-o` kind.
- Per-resource `*Columns()` functions live in `printer/{cluster,apikey,
  secret,member,tenant,invoice,plan}.go`.

### Per-resource table columns

Each resource has a `Columns() []Column` function. A `Column` has a `Name`, an `Extractor func(any) string`, and a `WideOnly bool`.

**Cluster** ([commands.md](./commands.md) has the example output):

| Column | Source | Wide only? |
|--------|--------|------------|
| NAME | `.name` | |
| TYPE | `.type` | |
| VERSION | `.version` | |
| PHASE | `.status.phase` | |
| HA | `.status.haPhase` → compact cell (`off` / `pending` / `healthy (n/m)` / `degraded …`) | |
| CPU | `.resources.cpu` | |
| MEM | `.resources.memory` | |
| AGE | `.createdAt` → relative | |
| ENDPOINT | `.status.endpoint` | ✓ |
| K8S-VERSION | `.status.kubernetesVersion` | ✓ |
| STORAGE | `.resources.storage` | ✓ |
| TAGS | `.tags`, then `.platformTags` with `(platform)` markers | ✓ |

**APIKey**:

| Column | Source | Wide only? |
|--------|--------|------------|
| ID | `.id` (truncated to 8 chars + `…`) | |
| NAME | `.displayName` | |
| ROLE | `.role` | |
| CREATED-BY | `.createdBy` | |
| LAST-USED | `.lastUsedAt` → relative or `never` | |
| AGE | `.createdAt` → relative | |
| EXPIRES | `.expiresAt` → relative or `never` | ✓ |
| ID-FULL | `.id` (full UUID) | ✓ |

**Secret**:

| Column | Source | Wide only? |
|--------|--------|------------|
| NAME | `.name` | |
| PHASE | `.status.phase` | |
| DELIVERED | Current targets reported `Synced`, as delivered/total | |
| AGE | `.createdAt` → relative | |
| PATH | `.secretPath` | ✓ |
| CLUSTERS | deduped cluster names from `.sync[].cluster`, comma-joined | ✓ |
| TAGS | `.tags`, then `.platformTags` with `(platform)` markers | ✓ |

**Vault entry metadata** (`kupe secret values get`): Path, Version, Updated,
Deleted and References. JSON and YAML include the metadata fields only, never
values. `values set -o json|yaml` contains `path`, `version` and
`refreshRequested`; its refresh hint goes to stderr. Purge warnings and typed
confirmation also go to stderr, leaving the success line on stdout.

**Member**:

| Column | Source | Wide only? |
|--------|--------|------------|
| EMAIL | `.email` | |
| ROLE | `.role` | |

**Invoice**:

| Column | Source | Wide only? |
|--------|--------|------------|
| NAME | `.name` | |
| PHASE | `.status.phase` | |
| ISSUED | `.status.issuedAt` | |
| START | `.billingPeriod.start` | ✓ |
| END | `.billingPeriod.end` | ✓ |

**Plan**:

| Column | Source | Wide only? |
|--------|--------|------------|
| NAME | `.name` | |
| DISPLAY | `.displayName` or `.name` | |
| MAX-CLUSTERS | `.maxClusters` | |
| MAX-DATABASES | `.maxDatabases`, or `-` when the server does not report it | |
| MAX-JOBS | `.maxJobs`, or `-` when the server does not report it | |
| MAX-REGISTRY-STORAGE | `.registry.maxStorage`, or `-` when the server reports no registry allowance | |
| POOL | `.resourcePool` formatted as CPU/MEM/STORAGE | |
| METRICS-SERIES | `.observabilityPool.maxActiveSeries` | ✓ |
| LOG-GB | `.observabilityPool.logIngestGB` | ✓ |

**Job** (`kupe job list`)

| Column | Source | Wide only |
| --- | --- | --- |
| NAME | `.name` | |
| CLUSTER | `.cluster` | |
| NAMESPACE | `.namespace` | |
| SCHEDULE | `.schedule.cron` with `(paused)` when paused, or `-` without a schedule | |
| PHASE | `.status.phase` | |
| AGE | Time since `.createdAt` | |
| IMAGE | `.image` | ✓ |
| SERVICE ACCOUNT | `.serviceAccountName` or `No cluster access` | ✓ |

`kupe job get` shows the Ready condition's message and the source of each
variable. Tables show literal variable names only. JSON and YAML include
the values. Job writes print one confirmation line on stdout by default.
With JSON or YAML, stdout carries the final job. Progress, image resolution
and the resume note go to stderr.

**Job runs** (`kupe job runs NAME`)

| Column | Source |
| --- | --- |
| RUN | `.id` |
| STATE | `.status.state` |
| STARTED BY | `.createdBy` |
| CREATED | Time since `.createdAt` |
| DURATION | Start to end, or start to now while running. Before start, `-` |
| MESSAGE | `.status.message` or `-` |

An empty list prints guidance on stderr. JSON and YAML return an empty
array on stdout. `kupe job runs NAME RUN` shows the full run. Tables quote
control characters in input, messages and results. JSON and YAML preserve
the original text.

By default `kupe job run NAME` prints only the ID. With `--wait`, progress
goes to stderr and stdout shows the ID, state and any reason, message
and result. A failed or cancelled run still prints its final details.
The cancel command prints whether cancellation is underway or complete.
JSON and YAML give the full run for both commands.

**Registry** (`kupe registry list`):

| Column | Source | Wide only? |
|--------|--------|------------|
| NAME | `.name` (always `registry`) | |
| PHASE | `.status.phase` | |
| ENDPOINT | `.status.endpoint` | |
| STORAGE | `.status.storageUsedBytes` in binary units, `of` `.status.storageLimitBytes` (`unlimited` for `-1`, left out while absent) | |
| REPOSITORIES | `.status.repositoryCount` | |
| AGE | `.createdAt` → relative | |
| PROTECTED | `.deletionProtection` → `on` / `off` | ✓ |
| LIMIT | `.storageLimit`, or `plan` when empty | ✓ |
| TAGS | `.tags`, then `.platformTags` with `(platform)` markers | ✓ |

**Cluster connection** (`kupe registry connection list`):

| Column | Source | Wide only? |
|--------|--------|------------|
| CLUSTER | `.cluster` | |
| PHASE | `.status.phase` | |
| PUSH-NAMESPACES | `.pushNamespaces` comma-joined, or `none` | |
| PULL-USERNAME | `.status.pullUsername` | |
| ROTATION | `pending` while `.status.rotation.pending`, else `none` | |
| AGE | `.createdAt` → relative | |
| PUSH-SECRET | `.secretName` | ✓ |
| PUSH-USERNAME | `.status.pushUsername` | ✓ |
| MESSAGE | `.status.message` | ✓ |
| TAGS | `.tags`, then `.platformTags` with `(platform)` markers | ✓ |

**Repository** (`kupe registry repo list`):

| Column | Source | Wide only? |
|--------|--------|------------|
| REPOSITORY | `.name` | |
| IMAGES | `.imageCount` | |
| PULLS | `.pullCount` | |
| UPDATED | `.updatedAt` → relative | |
| PULL-REFERENCE | `.pullReference` | ✓ |
| CREATED | `.createdAt` → relative | ✓ |

**Image** (`kupe registry image list`; `-o name` prints `REPOSITORY@DIGEST`):

| Column | Source | Wide only? |
|--------|--------|------------|
| DIGEST | `.digest`, `sha256:` and the first 12 hex characters | |
| TAGS | `.tags[].name` comma-joined, or `untagged` | |
| SIZE | `.size` in binary units (`46.0 MiB`) | |
| PLATFORMS | `.platforms[]` as `os/architecture[/variant]` | |
| PUSHED | `.pushedAt` → relative | |
| TYPE | `.type` | ✓ |
| LAST-PULLED | `.lastPulledAt` → relative or `never` | ✓ |
| FULL-DIGEST | `.digest` | ✓ |

**Registry token** (`kupe registry token list`; never a secret):

| Column | Source | Wide only? |
|--------|--------|------------|
| ID | `.id` | |
| NAME | `.displayName` | |
| KIND | `.kind` (`token` or `session`) | |
| ACCESS | `.access` | |
| CREATED-BY | `.createdBy` | |
| EXPIRES | `.expiresAt` → relative | |
| LAST-USED | `.lastUsedAt` → relative or `never` | |
| PHASE | `.status.phase` | ✓ |
| USERNAME | `.username` | ✓ |
| AGE | `.createdAt` → relative | ✓ |

**Cluster access token** (`kupe cluster access-tokens list`; never a token):

| Column | Source | Wide only? |
|--------|--------|------------|
| ID | `.id` | |
| NAME | `.displayName` | |
| ROLE | `.access.role` | |
| CREATED-BY | `.createdBy` | |
| EXPIRES | `.expiresAt` → date (UTC) | |
| STATUS | `Collected` when `.collected` and Ready, else `.status.phase` (`Pending` when unset) | |
| CREATED | `.createdAt` → date (UTC) | ✓ |

Column rendering uses `text/tabwriter` with 2-space padding. No unicode box characters in plain mode (breaks `awk`).

### Color in tables

Colors are applied per-cell by the `Extractor` only when `iostreams.ColorEnabled`. Convention:

| Value | Color | Library |
|-------|-------|---------|
| `Running` | green | `lipgloss.Color("10")` (ANSI bright green) |
| `Provisioning`, `Upgrading` | yellow | ANSI yellow |
| `Degraded`, `Terminating` | red | ANSI bright red |
| `Pending` | dim | ANSI faint |

The palette is defined in `internal/ux/style.go`. `NO_COLOR` or non-TTY strips colors entirely.

## TTY detection

Implemented once in `internal/cli/iostreams.go`:

```go
type IOStreams struct {
    In, Out, ErrOut  io.Writer   // buffers in tests; os.Stdin/Stdout/Stderr in prod
    stdinIsTTY       bool
    stdoutIsTTY      bool
    stderrIsTTY      bool
    ColorEnabled     bool
    SpinnersEnabled  bool
    PromptsEnabled   bool
}

func System() *IOStreams {
    // Detects once at startup using golang.org/x/term.IsTerminal(fd)
    // Computes ColorEnabled / SpinnersEnabled / PromptsEnabled per the rules below.
}
```

Rules (already referenced in [design.md](./design.md), reproduced here for completeness):

- **ColorEnabled** = `stdoutIsTTY` AND `NO_COLOR` unset AND `--no-color` unset AND `$TERM != "dumb"`.
- **SpinnersEnabled** = `stderrIsTTY` AND `CI` unset AND `-q` unset AND `KUPE_NO_PROGRESS` unset.
- **PromptsEnabled** = `stdinIsTTY` AND `stderrIsTTY`. Destructive commands still bypass the prompt when their local `--yes` flag is set.

Detection happens once. The `IOStreams` is threaded through the factory into every command; no function ever re-detects or reads these env vars directly.

## stdout vs stderr contract

**Every byte written to stdout is "data"**. Every byte on stderr is free-form. This contract is enforced by threading `f.IOStreams.Out` and `f.IOStreams.ErrOut` through commands and never using `os.Stdout` / `os.Stderr` directly.

| Goes to stdout | Goes to stderr |
|----------------|----------------|
| Resource renders (`table`, `json`, `yaml`, …) | Info/status messages (`✓ Logged in as …`) |
| kubeconfig YAML (`kupe cluster kubeconfig`) | Prompts (`? Tenant:`) |
| `ExecCredential` JSON (`kupe auth get-token`) | Spinners and progress |
| API key secret (one-time) | Warnings, errors, deprecations |
| Registry access token secret (`kupe registry token create`, one-time) | The token's details and `docker login` line (TTY only) |
| Cluster access token kubeconfig (`kupe cluster access-tokens create`, one-time; nothing with `--merge`) | The token's ID, expiry and revoke command (TTY only); `--merge`'s "Merged" line |
| Registry login credential (`kupe registry login --no-store -o json` only) | `kupe registry login`'s "Logged in" line and the unencrypted-storage warning |
| `kupe completion <shell>` | `-v` debug traces |

A user doing `kupe cluster list > /tmp/clusters.txt 2>/dev/null` should get exactly the table (or JSON, etc.). Progress, spinners, and "✓ …" checkmarks go to `/dev/null`.

## Long-running operations

`cluster create`, `cluster delete`, `cluster update`, and explicit `cluster wait` use a polling loop (see [architecture.md](./architecture.md)). Rendering of progress is split two ways by `iostreams.SpinnersEnabled`:

### TTY path (`SpinnersEnabled = true`)

A standalone Bubbletea program runs during the wait. It owns one line of the terminal (stderr). The model is minimal:

```go
type model struct {
    spinner     spinner.Model
    startedAt   time.Time
    phase       string
    last        time.Time
}

func (m model) View() string {
    elapsed := humaniseElapsed(time.Since(m.startedAt))
    return fmt.Sprintf("%s %s [%s]  %s",
        m.spinner.View(),
        PhaseStyle(m.phase).Render(m.phase),
        elapsed,
        m.label,
    )
}
```

A `tea.Cmd` polls immediately and then with exponential backoff from 2s to 10s, returning a phase/done/error result. On a terminal phase (`Running` / gone / `Degraded`), the program quits. The wait returns and the normal command output resumes.

`bubbles/spinner.Dot` is the default frame style. There is currently no env
var to pick a different style — the spinner is a single constant. If that
turns out to matter (e.g., a terminal that renders dots poorly), we'll add
a `KUPE_SPINNER` knob at that point.

### CI path (`SpinnersEnabled = false`)

One newline-terminated status line per phase transition, on stderr, no ANSI:

```
[00:00] Pending
[00:04] Provisioning
[02:04] Running
[02:04] cluster prod ready
```

The timestamp is elapsed time from the command start (not wall-clock), so CI log scrollback stays useful even across replays. Lines are flushed immediately — no buffering.

If the phase hasn't changed between polls, no line is emitted. This keeps CI logs reasonable for a 15-minute cluster upgrade (~10 lines, not 450).

### Ctrl+C behavior

The command's `context.Context` is canceled by the Cobra signal handler. The waiter exits cleanly:

```
^C
Error: stopped waiting; cluster "prod" is still being created on Kupe Cloud
  check status:  kupe cluster get prod
  resume wait:   kupe cluster wait prod
  abandon:       kupe cluster delete prod
```

Exit code is `130` (standard Unix `128 + SIGINT`). The cluster keeps provisioning — it's the operator's job, not the CLI's. This matches `kubectl apply -f` and `gh pr merge --auto` behavior.

## Error rendering

Errors go through `internal/cli/exit.go`. For table output (default):

```
Error: cluster "prod" not found
  run "kupe cluster list" to see available clusters
  (request-id: 7a3b9e41-abcd-4567-8901-abcdef123456)
```

Body:
- Line 1: `Error: <message>`
- Indented hint lines: classification-specific guidance.
- Indented `(request-id: ...)` when the error carries one.

Errors are always rendered as text today, even when `-o json` is set. Scripts should parse stdout only on success and use the process exit code for failure classification.

### Hints

Commands that can provide a concrete next step attach one or more indented hint lines below the main message. API errors that are returned directly may only include the server message and request ID.

| Class | Hint |
|-------|------|
| `Unauthorized` | `run "kupe auth login" to re-authenticate` |
| `Forbidden` | `your API key has role "readonly"; ask an admin for write access` |
| `Forbidden`, code `tenant_access_denied` | Added by `Execute` to any command that set no hint of its own: `current context: NAME`, `switch with: kupe config use-context NAME (your contexts: …)`, `or log in to the tenant you want: kupe auth login --tenant NAME`. When `--tenant` or `KUPE_TENANT` picked the tenant, it names that instead; when `--context` or `KUPE_CONTEXT` picked the context, it says to pass another or change or unset the variable, since `use-context` would not help. Keyed on the code, never the message (`internal/cmd/tenant_access_hint.go`). `kupe auth login` keeps its own message for this code: `you are not a member of tenant "NAME"`, hint `check the tenant name, or ask one of the tenant's admins to add you` |
| `NotFound` | `run "kupe <resource> list" to see available resources` |
| `Validation` | `run "kupe <cmd> --help" for flag reference` |
| `Conflict` | `another caller modified the resource; retry` (for 412) |
| | `a resource with this name already exists` (for 409) |
| `RateLimited` | `you've been rate limited; retry in <Retry-After>` |
| `Unavailable` | `the resource is not yet ready; use "kupe cluster wait <name>"` |
| Timeout | `the operation did not complete before --wait-timeout; use "kupe cluster get <name>" to check status` |

## Quiet mode (`-q` / `--quiet`)

- Disables the animated spinner path by setting `SpinnersEnabled=false`.
- Does **not** change stdout. `-o json` still produces JSON; `table` still produces a table.
- Does **not** bypass confirmation prompts; destructive commands still require `--yes` in non-TTY usage.

Current long-running commands fall back to the plain stderr progress renderer when spinners are disabled.

## Verbose mode (`-v` / `--verbose`)

- Enables debug logging to stderr.
- Logs: HTTP method, path, status, duration, and request ID for each round trip.
- Never logs tokens, `Authorization` headers, or full request/response bodies.

`-v -v` reserved for future expansion (trace-level). For now `-v` only has one level.

## Pager behavior

Large outputs (`cluster list` across many clusters, `get -o yaml` of big objects) do **not** auto-page. Users pipe to `less` themselves:

```bash
kupe cluster list | less
```

Reasons:

- Detecting a TTY + user preference is fragile (`$PAGER` unset, `$LESS` weirdness, interactions with `CI=true`).
- Scripts that happen to run on a TTY (interactive shell) should not silently invoke a pager.

A future `--pager` flag could opt in; not scoped for v1.

## Internationalization

All user-facing strings are English in v1. No `i18n` package, no message catalogs. If we localize later, the stdout data format stays English (scripts depend on it); only stderr status/prompts are translated.

## App output

App detail includes its environment summary. Environment detail keeps desired
runtime configuration, phase, requested deployment outcome, requested/active/last
successful releases and recovery in separate rows. Domains include their DNS
records and secret status includes missing key names. Literal variables are
configuration; Vault references remain references and no Vault values are fetched.
Structured output preserves the API objects. Deployment notices go to stderr.

## Resource tag output

All eight taggable kinds (cluster, database, registry, app, app environment,
secret, database binding and registry connection) show tags in these views:

| View | Tag field | Behaviour |
|------|-----------|-----------|
| Default list table | — | Tags do not add a column. |
| Wide list table | TAGS | User tags followed by marked platform tags. |
| Get detail | `Tags:` | One aligned row, including `(none)` when empty. |
| JSON/YAML | `tags`, `platformTags` | Raw maps; `platformTags` omitted when empty. |

For database, database binding, app and app environment list tables, TAGS is
also a wide-only column. Database bindings repeat it on each namespace row;
the get detail shows it once on the binding.

User pairs are sorted by key as `key=value`, then platform pairs are sorted by
key as `key=value (platform)`, joined with `, `. Empty values remain `key=`;
both maps empty renders `(none)`. Keys or values containing control characters
are Go-quoted, for example `note="line\nbreak"`, so they stay on one line.
User and platform tags sharing a key remain visibly separate.

List commands accept repeatable `--tag key` or `--tag key=value` filters, sent
unchanged to the API. Commas remain literal. For example:

```bash
kupe cluster list --tag team=payments --tag env -o wide
kupe database list --tag team=payments --phase running
kupe secret list --tag app=shop -o json
```

Tag predicates combine with AND on the server; `--phase` continues to filter
the returned resources locally on service-backed lists.
