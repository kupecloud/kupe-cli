package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

func TestTagListFiltersAndResponseFields(t *testing.T) {
	for _, kind := range []string{"clusters", "databases", "registries", "apps", "environments", "secrets", "database bindings", "registry bindings"} {
		t.Run(kind, func(t *testing.T) {
			path := map[string]string{"clusters": "clusters", "databases": "databases", "registries": "registries", "apps": "apps", "environments": "apps/shop/environments", "secrets": "secrets", "database bindings": "databases/db/bindings", "registry bindings": "registries/registry/bindings"}[kind]
			c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				expectRequest(t, r, http.MethodGet, "/api/v1/tenants/acme/"+path)
				if got := r.URL.RawQuery; got != "tag=team%3Dpayments&tag=env" {
					t.Errorf("query = %q", got)
				}
				fmt.Fprintln(w, `{"items":[{"name":"one","tags":{"team":"payments","empty":""},"platformTags":{"app":"shop","environment":"prod"}}]}`)
			})
			ctx := context.Background()
			tags := []string{"team=payments", "env"}
			var items any
			var err error
			switch kind {
			case "clusters":
				items, err = c.Clusters().List(ctx, tags...)
			case "databases":
				items, err = c.Databases().List(ctx, tags...)
			case "registries":
				items, err = c.Registries().List(ctx, tags...)
			case "apps":
				items, err = c.Apps().List(ctx, tags...)
			case "environments":
				items, err = c.AppEnvironments("shop").List(ctx, tags...)
			case "secrets":
				items, err = c.ListSecrets(ctx, tags...)
			case "database bindings":
				items, err = c.ListDatabaseBindings(ctx, "db", tags...)
			case "registry bindings":
				items, err = c.RegistryBindings("registry").List(ctx, tags...)
			}
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(items)
			if err != nil {
				t.Fatal(err)
			}
			var decoded []struct{ Tags, PlatformTags map[string]string }
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if len(decoded) != 1 || !reflect.DeepEqual(decoded[0].Tags, map[string]string{"team": "payments", "empty": ""}) || !reflect.DeepEqual(decoded[0].PlatformTags, map[string]string{"app": "shop", "environment": "prod"}) {
				t.Fatalf("tags lost: %s", data)
			}
		})
	}
}

func TestTagRequestBodies(t *testing.T) {
	for _, tags := range []map[string]string{{"team": "payments"}, {}} {
		want, _ := json.Marshal(map[string]any{"tags": tags})
		for _, patch := range []any{
			PatchClusterRequest{Tags: &tags}, PatchDatabaseRequest{Tags: &tags}, PatchRegistryRequest{Tags: &tags}, PatchAppRequest{Tags: &tags}, PatchAppEnvironmentRequest{Tags: &tags}, PatchSecretRequest{Tags: &tags}, PatchDatabaseBindingRequest{Tags: &tags}, PatchRegistryBindingRequest{Tags: &tags},
		} {
			got, err := json.Marshal(patch)
			if err != nil || string(got) != string(want) {
				t.Errorf("%T = %s, %v; want %s", patch, got, err, want)
			}
		}
	}
	for _, request := range []any{
		CreateClusterRequest{Tags: map[string]string{"a": ""}}, CreateDatabaseRequest{Tags: map[string]string{"a": ""}}, CreateRegistryRequest{Tags: map[string]string{"a": ""}}, CreateAppRequest{Tags: map[string]string{"a": ""}}, CreateAppEnvironmentRequest{Tags: map[string]string{"a": ""}}, CreateSecretRequest{Tags: map[string]string{"a": ""}}, CreateDatabaseBindingRequest{Tags: map[string]string{"a": ""}}, CreateRegistryBindingRequest{Tags: map[string]string{"a": ""}},
	} {
		got, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		var body struct{ Tags map[string]string }
		if err := json.Unmarshal(got, &body); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(body.Tags, map[string]string{"a": ""}) {
			t.Errorf("%T dropped tags: %s", request, got)
		}
	}
	sync := []SyncTarget{}
	body, err := json.Marshal(PatchSecretRequest{Sync: &sync})
	if err != nil || string(body) != `{"sync":[]}` {
		t.Fatalf("explicit sync clear = %s, %v", body, err)
	}
}

func TestTagListWithoutFiltersPreservesURL(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" || r.URL.ForceQuery {
			t.Errorf("unexpected query: %s", r.URL)
		}
		fmt.Fprintln(w, `{"items":[]}`)
	})
	if _, err := c.Clusters().List(context.Background()); err != nil {
		t.Fatal(err)
	}
}
