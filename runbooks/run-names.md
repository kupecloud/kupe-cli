# Troubleshooting run names

Use `kupe run-name list` or `kupe run-name get NAME` to see the cluster,
state, and objects using a claim. Use `-o json` to capture the API fields.

- If `check` reports a name as taken, run `get NAME` to see whether your
  tenant already holds it. A repeat `create NAME --cluster CLUSTER` on the
  same cluster succeeds. A name in its release cooldown is available to
  the tenant that released it.
- If a move or release is refused because the name is in use, the error
  lists each blocking object's kind, namespace, and name. Review those
  objects on the current cluster before retrying.
- If a move exits 5 after an ETag mismatch, the CLI has already retried
  once. Inspect the current claim before repeating the move.
- If a release is refused because ten names are already released, inspect
  the released claims and their `releasedAt` timestamps with
  `kupe run-name list -o json`. Follow the API message for the next step.

## Live verification

Set `KUPE_LIVE_RUN_NAME_CLUSTER` to an existing cluster that can serve
run names in the live test tenant, and configure the
[live suite prerequisites](../docs/testing.md#layer-4--live-kupe-api-make-test-live).
Run `make test-live` with enough plan quota to claim a name and room
under the ten-released-name limit. `TestRunNameLifecycle` claims a unique
name and releases it, which leaves a cooldown record for 30 days.
