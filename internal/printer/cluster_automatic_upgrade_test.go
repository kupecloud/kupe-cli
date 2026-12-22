package printer

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/kupecloud/kupe-cli/internal/client"
)

// automaticUpgradeCluster decodes an API response, so the tests cover the
// wire field names. automatic is the raw status.automaticUpgrade value, or
// empty to leave the field out.
func automaticUpgradeCluster(t *testing.T, automatic string) *client.Cluster {
	t.Helper()
	status := `{"phase":"Running"}`
	if automatic != "" {
		status = `{"phase":"Running","automaticUpgrade":` + automatic + `}`
	}
	var c client.Cluster
	if err := json.Unmarshal([]byte(`{"name":"prod","status":`+status+`}`), &c); err != nil {
		t.Fatal(err)
	}
	return &c
}

func TestClusterGetAutomaticUpgradeLine(t *testing.T) {
	const line = "Automatic Upgrade:  to 1.37 on or after 2027-06-28 06:00 UTC\n"
	tests := []struct {
		name      string
		automatic string
		want      string
	}{
		{"set", `{"from":"1.36","to":"1.37","at":"2027-06-28T06:00:00Z","paused":false}`, line},
		{"non-UTC time prints as UTC", `{"from":"1.36","to":"1.37","at":"2027-06-27T23:00:00-07:00","paused":false}`, line},
		{"paused", `{"from":"1.36","to":"1.37","at":"2027-06-28T06:00:00Z","paused":true}`, ""},
		{"absent", "", ""},
		{"null", `null`, ""},
		{"no time", `{"from":"1.36","to":"1.37","at":"","paused":false}`, ""},
		{"unparsable time", `{"from":"1.36","to":"1.37","at":"2027-06-28 06:00","paused":false}`, ""},
		{"no version", `{"from":"1.36","to":"","at":"2027-06-28T06:00:00Z","paused":false}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := RenderOne(&out, &Format{Kind: Table}, automaticUpgradeCluster(t, tt.automatic), clusterDetailColumns(false), Cluster.Name); err != nil {
				t.Fatal(err)
			}
			got := ""
			for l := range strings.Lines(out.String()) {
				if strings.HasPrefix(l, "Automatic Upgrade") {
					got += l
				}
			}
			if got != tt.want {
				t.Errorf("got %q, want %q in:\n%s", got, tt.want, out.String())
			}
		})
	}
}

func TestClusterAutomaticUpgradeStructuredOutput(t *testing.T) {
	// paused and a non-UTC time: neither is printed as a line, and json and
	// yaml still carry both as received.
	const received = `{"from":"1.36","to":"1.37","at":"2027-06-28T07:00:00+01:00","paused":true}`
	const unpaused = `{"from":"1.36","to":"1.37","at":"not a time","paused":false}`
	formats := []struct {
		name      string
		kind      Kind
		unmarshal func([]byte, any) error
	}{
		{"json", JSON, json.Unmarshal},
		{"yaml", YAML, yaml.Unmarshal},
	}
	for _, f := range formats {
		for _, automatic := range []string{received, unpaused, ""} {
			t.Run(f.name+" "+automatic, func(t *testing.T) {
				var out bytes.Buffer
				if err := RenderOne(&out, &Format{Kind: f.kind}, automaticUpgradeCluster(t, automatic), clusterDetailColumns(false), Cluster.Name); err != nil {
					t.Fatal(err)
				}
				var got struct {
					Status map[string]any `json:"status" yaml:"status"`
				}
				if err := f.unmarshal(out.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				value, present := got.Status["automaticUpgrade"]
				if automatic == "" {
					if present {
						t.Fatalf("absent field printed:\n%s", out.String())
					}
					return
				}
				var want map[string]any
				if err := json.Unmarshal([]byte(automatic), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(value, any(want)) {
					t.Errorf("got %#v, want %#v in:\n%s", value, want, out.String())
				}
			})
		}
	}
}
