package registry

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
)

func TestListTagFilters(t *testing.T) {
	fake := seeded()
	fake.RegistryBindingsByName["cluster"] = &client.RegistryBinding{Name: "cluster", Cluster: "cluster"}
	f := factoryWith(t, fake)
	_, _, err := run(f, "connection", "list", "--tag", "team=payments,api", "--tag", "env", "-o", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fake.ListTagFilters["ListRegistryBindings"], [][]string{{"team=payments,api", "env"}}) {
		t.Fatalf("filters = %v", fake.ListTagFilters)
	}
	out := f.IOStreams.Out.(interface{ String() string }).String()
	if !strings.Contains(out, "cluster") {
		t.Fatalf("fake filtered the response: %s", out)
	}
}
