# Inspecting and editing resource tags

Use `kupe <kind> list --tag team=payments --tag env -o wide` to request the
intersection of an exact user/platform tag match and key presence. Each
`--tag` is sent to the API; commas are literal and matches are case-sensitive.
The API accepts at most ten predicates. On service lists, add `--phase running`
to filter the server's result by lifecycle phase locally.

The supported list commands are cluster, database, registry, app, app env,
secret, database binding and registry connection. Bindings need their parent
database name; app environments need their parent app name.

If a filtered list is unexpectedly empty, inspect the resource with its `get`
command: `Tags:` shows user pairs and read-only platform pairs marked
`(platform)`. Use `-o json` or `-o yaml` to distinguish exact keys and values,
including empty values. `-o wide` adds TAGS to lists; the default table omits it.
`(none)` means neither user nor platform tags were returned. Control characters
are quoted in human output.

Platform tags `app` and `environment` describe App-owned objects. To change
user tags on an App-owned object, tag its app environment instead; the API
rejects direct tag edits on those objects. API tag patches require the current
ETag in `If-Match`, replace the
whole user map, and clear it with `"tags":{}`. Tags never trigger a deployment
or restart. Validation messages come from admission through the API.

For client field and patch semantics, see [API client](../docs/api-client.md#resource-tags).

## Editing tags

Use the resource's `tag` group with an admin key. For example:

```bash
kupe cluster tag set web --tag team=payments --tag cost-centre=
kupe cluster tag remove web cost-centre
kupe registry tag clear
kupe app env tag set shop prod --tag team=payments -o json
```

The same verbs exist for database, app, secret, database binding (DATABASE NAME)
and registry connection (CLUSTER). Registry resource tags take no name;
`registry tag delete REPOSITORY:TAG` removes an image tag instead.
`--tag key=value` also repeats on the eight create operations; app environment
create merges flags over file tags, with flags winning. Environment update
never changes tags. See [command reference](../docs/commands.md#resource-tags).

An unchanged edit prints `Tags unchanged: nothing to update.` on stderr and
renders the current resource without sending a PATCH. `remove` refuses the
whole edit with exit 4 if any requested user key is absent, including a key
that exists only as a platform tag. Inspect `get -o json` before retrying.

A 412 triggers one re-read and retry automatically. A second 412 exits 5 with
`concurrent update contention; retry`: inspect current tags, coordinate with
other writers and repeat the intended edit. Do not bypass ETag protection.
An App-owned denial is printed unchanged; edit the owning app environment.
A readonly key cannot edit tags (exit 3), but can inspect and filter them.

## Engineer verification

After kupe-api TAG-2..4 are deployed, run `make test-live` with an admin
`KUPE_API_TOKEN`, a non-production `KUPE_API_URL` and `KUPE_TEST_TENANT=kupe-test`.
`TestLiveTags` creates definitions without sync targets, verifies edits and
filtering, mints a short-lived readonly key to verify denial, and cleans up
with `t.Cleanup`. No cluster or Vault value is needed for this fixture.
The builder gate compiles/vets live tests; it does not execute them.
