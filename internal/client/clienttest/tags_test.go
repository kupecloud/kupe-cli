package clienttest

import (
	"context"
	"reflect"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
)

func TestListRecordsTagPredicatesWithoutMatching(t *testing.T) {
	fake := New()
	fake.ClustersByName["untagged"] = &client.Cluster{Name: "untagged"}
	predicates := []string{"team=payments,api", "env"}
	items, err := fake.Clusters().List(context.Background(), predicates...)
	if err != nil || len(items) != 1 || items[0].Name != "untagged" {
		t.Fatalf("list = %v, %v; fake must not filter", items, err)
	}
	predicates[0] = "caller mutation"
	if _, err := fake.Clusters().List(context.Background(), "empty="); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"team=payments,api", "env"}, {"empty="}}
	if !reflect.DeepEqual(fake.ListTagFilters["ListClusters"], want) {
		t.Fatalf("recorded filters = %v, want %v", fake.ListTagFilters, want)
	}
}
