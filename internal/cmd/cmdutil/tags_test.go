package cmdutil

import (
	"errors"
	"reflect"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

func TestParseTagFlags(t *testing.T) {
	for _, tt := range []struct {
		name  string
		flags []string
		want  map[string]string
		err   string
	}{
		{name: "assignment", flags: []string{"a=b"}, want: map[string]string{"a": "b"}},
		{name: "empty value", flags: []string{"a="}, want: map[string]string{"a": ""}},
		{name: "equals", flags: []string{"a=b=c"}, want: map[string]string{"a": "b=c"}},
		{name: "comma", flags: []string{"a=b,c"}, want: map[string]string{"a": "b,c"}},
		{name: "missing equals", flags: []string{"a"}, err: "use --tag key=value (value may be empty: key=)"},
		{name: "empty key", flags: []string{"=b"}, err: "tag key must not be empty"},
		{name: "duplicate", flags: []string{"team=a", "team=b"}, err: `tag key "team" given twice`},
		{name: "case sensitive", flags: []string{"Team=A", "team=b"}, want: map[string]string{"Team": "A", "team": "b"}},
		{name: "no normalisation", flags: []string{" a = b "}, want: map[string]string{" a ": " b "}},
		{name: "no validation", flags: []string{"a=\x00"}, want: map[string]string{"a": "\x00"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTagFlags(tt.flags)
			if tt.err != "" {
				var ce *cli.Error
				if !errors.As(err, &ce) || ce.Msg != tt.err || ce.Code != cli.ExitMisuse {
					t.Fatalf("error = %v", err)
				}
			} else if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, %v; want %v", got, err, tt.want)
			}
		})
	}
}

func TestListCmdTagFiltersAlongsidePhase(t *testing.T) {
	fake := clienttest.New()
	fake.RegistriesByName["running"] = &client.Registry{Name: "running", Status: &client.RegistryStatus{Phase: client.PhaseRunning}}
	fake.RegistriesByName["pending"] = &client.Registry{Name: "pending", Status: &client.RegistryStatus{Phase: client.PhasePending}}
	f := singletonFactory(t, fake)
	if err := execute(singleton.ListCmd(f, Help{}), "--tag", "team=payments,api", "--tag", "env", "--tag", "a=b=c", "--phase", "running", "-o", "name"); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"team=payments,api", "env", "a=b=c"}}
	if !reflect.DeepEqual(fake.ListTagFilters["ListRegistrys"], want) {
		t.Fatalf("filters = %v", fake.ListTagFilters)
	}
	if got := f.IOStreams.Out.(interface{ String() string }).String(); got != "running\n" {
		t.Fatalf("output = %q", got)
	}
}
