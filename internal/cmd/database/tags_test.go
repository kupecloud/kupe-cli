package database

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func TestListTagFilters(t *testing.T) {
	fake := clienttest.New()
	fake.DatabasesByName["db"] = &client.Database{Name: "db"}
	fake.DatabaseBindings["binding"] = &client.DatabaseBinding{Name: "binding", Database: "db"}
	f := factoryWith(t, fake)
	_, _, err := run(f, newBindingListCmd(f), "db", "--tag", "team=payments,api", "--tag", "env", "-o", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fake.ListTagFilters["ListDatabaseBindings:db"], [][]string{{"team=payments,api", "env"}}) {
		t.Fatalf("filters = %v", fake.ListTagFilters)
	}
	out := f.IOStreams.Out.(interface{ String() string }).String()
	if !strings.Contains(out, "binding") {
		t.Fatalf("fake filtered the response: %s", out)
	}
}
