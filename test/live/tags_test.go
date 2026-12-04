//go:build live

package live

import (
	"maps"
	"strings"
	"testing"
)

// TestLiveTags needs TAG-2..4 deployed and an admin token for kupe-test.
// Definitions have no sync targets, so no cluster or stored values are needed.
func TestLiveTags(t *testing.T) {
	type taggedSecret struct {
		Name string            `json:"name"`
		Tags map[string]string `json:"tags"`
	}
	name, sibling := uniqueName("cli-tags"), uniqueName("cli-untagged")
	for _, secretName := range []string{name, sibling} {
		args := []string{"secret", "create", secretName, "--path", "cli-live/" + secretName, "--wait=false"}
		if secretName == name {
			args = append(args, "--tag", "team=payments")
		}
		var created taggedSecret
		runCLIJSON(t, &created, args...)
		t.Cleanup(func() { _ = runCLI(t, "secret", "delete", secretName, "--yes", "--wait=false") })
		if secretName == name && !maps.Equal(created.Tags, map[string]string{"team": "payments"}) {
			t.Fatalf("created tags=%v", created.Tags)
		}
	}
	var listed []taggedSecret
	runCLIJSON(t, &listed, "secret", "list", "--tag", "team=payments")
	found := false
	for _, item := range listed {
		if item.Name == sibling {
			t.Fatal("tag filter returned untagged sibling")
		}
		if item.Name == name {
			found = true
		}
	}
	if !found {
		t.Fatal("tag filter omitted tagged secret")
	}

	var updated taggedSecret
	runCLIJSON(t, &updated, "secret", "tag", "set", name, "--tag", "cost-centre=", "--tag", "stage=test")
	if !maps.Equal(updated.Tags, map[string]string{"team": "payments", "cost-centre": "", "stage": "test"}) {
		t.Fatalf("set tags=%v", updated.Tags)
	}
	updated = taggedSecret{}
	runCLIJSON(t, &updated, "secret", "tag", "remove", name, "stage")
	if !maps.Equal(updated.Tags, map[string]string{"team": "payments", "cost-centre": ""}) {
		t.Fatalf("remove tags=%v", updated.Tags)
	}

	var key struct{ ID, Token string }
	runCLIJSON(t, &key, "apikey", "create", "--name", uniqueName("cli-tags-readonly"), "--role", "readonly", "--expires-at", "1h")
	t.Cleanup(func() { _ = runCLI(t, "apikey", "delete", key.ID, "--yes") })
	if key.ID == "" || key.Token == "" {
		t.Fatal("readonly key was not created")
	}
	denied := runCLIWithToken(t, key.Token, "secret", "tag", "set", name, "--tag", "team=forbidden")
	if strings.Contains(denied.stdout+denied.stderr, key.Token) {
		t.Fatal("readonly token leaked")
	}
	assertNoTokenLeak(t, denied.stdout+denied.stderr)
	if denied.exitCode != 3 {
		t.Fatalf("readonly tag set exit=%d; want 3", denied.exitCode)
	}
	var unchanged taggedSecret
	runCLIJSON(t, &unchanged, "secret", "get", name)
	if !maps.Equal(unchanged.Tags, updated.Tags) {
		t.Fatalf("readonly write changed tags: %v", unchanged.Tags)
	}
	updated = taggedSecret{}
	runCLIJSON(t, &updated, "secret", "tag", "clear", name)
	if len(updated.Tags) != 0 {
		t.Fatalf("clear tags=%v", updated.Tags)
	}
}
