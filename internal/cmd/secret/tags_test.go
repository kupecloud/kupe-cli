package secret

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func TestListTagFilters(t *testing.T) {
	fake := clienttest.New()
	fake.Secrets["untagged"] = &client.Secret{Name: "untagged"}
	f := factoryWith(t, fake)
	err := exec(newListCmd(f), "--tag", "team=payments,api", "--tag", "env", "-o", "json")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fake.ListTagFilters["ListSecrets"], [][]string{{"team=payments,api", "env"}}) {
		t.Fatalf("filters = %v", fake.ListTagFilters)
	}
	out := f.IOStreams.Out.(interface{ String() string }).String()
	if !strings.Contains(out, "untagged") {
		t.Fatalf("fake filtered the response: %s", out)
	}
}
