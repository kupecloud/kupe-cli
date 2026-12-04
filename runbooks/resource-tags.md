# Inspecting resource tags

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
rejects direct tag edits on those objects. Tag editing commands are added by
TAG-10. API tag patches require the current ETag in `If-Match`, replace the
whole user map, and clear it with `"tags":{}`. Tags never trigger a deployment
or restart. Validation messages come from admission through the API.

For client field and patch semantics, see [API client](../docs/api-client.md#resource-tags).
