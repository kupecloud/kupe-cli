package printer

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
)

func TestFormatTags(t *testing.T) {
	for _, tt := range []struct {
		name           string
		user, platform map[string]string
		want           string
	}{
		{name: "none", want: "(none)"},
		{name: "empty maps", user: map[string]string{}, platform: map[string]string{}, want: "(none)"},
		{name: "sort and mark", user: map[string]string{"z": "", "a": "b=c,d"}, platform: map[string]string{"environment": "prod", "app": "shop"}, want: "a=b=c,d, z=, app=shop (platform), environment=prod (platform)"},
		{name: "same key", user: map[string]string{"app": "mine"}, platform: map[string]string{"app": "shop"}, want: "app=mine, app=shop (platform)"},
		{name: "control characters", user: map[string]string{"new\nline": "tab\tvalue", "escape": "\x1b[31m", "del": "\x7f"}, want: `del="\x7f", escape="\x1b[31m", "new\nline"="tab\tvalue"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatTags(tt.user, tt.platform); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTagPrinterGoldens(t *testing.T) {
	tagPrinterTest(t, "cluster", Cluster.One, Cluster.List)
	tagPrinterTest(t, "database", Database.One, Database.List)
	tagPrinterTest(t, "registry", Registry.One, Registry.List)
	tagPrinterTest(t, "app", App.One, App.List)
	tagPrinterTest(t, "environment", AppEnvironment.One, AppEnvironment.List)
	tagPrinterTest(t, "secret", func(io *cli.IOStreams, f *Format, s *client.Secret) error {
		return RenderOne(io.Out, f, s, SecretDetailColumns(false), func(s *client.Secret) string { return s.Name })
	}, func(io *cli.IOStreams, f *Format, s []client.Secret) error {
		return RenderList(io.Out, f, s, SecretColumns(false), func(s client.Secret) string { return s.Name })
	})
	tagPrinterTest(t, "database-binding", DatabaseBinding.One, DatabaseBinding.List)
	tagPrinterTest(t, "registry-binding", RegistryBinding.One, RegistryBinding.List)
}

func tagPrinterTest[T any](t *testing.T, kind string, one func(*cli.IOStreams, *Format, *T) error, list func(*cli.IOStreams, *Format, []T) error) {
	t.Helper()
	t.Run(kind, func(t *testing.T) {
		var item T
		// All resource timestamps are in the future to make ages deterministic.
		if err := json.Unmarshal([]byte(`{"name":"sample","environment":"prod","cluster":"cluster","namespaces":["api","worker"],"createdAt":"2099-01-01T00:00:00Z","tags":{"team":"payments","empty":"","control":"line\nbreak"},"platformTags":{"environment":"prod","app":"shop"}}`), &item); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"get", "wide", "table", "json", "yaml", "none"} {
			t.Run(mode, func(t *testing.T) {
				io, _, _ := cli.Test()
				var out bytes.Buffer
				io.Out = &out
				formatName := mode
				if mode == "get" || mode == "none" {
					formatName = "table"
				}
				format, err := Parse(formatName)
				if err != nil {
					t.Fatal(err)
				}
				switch mode {
				case "none":
					var empty T
					err = one(io, format, &empty)
				case "wide", "table":
					err = list(io, format, []T{item})
				default:
					err = one(io, format, &item)
				}
				if err != nil {
					t.Fatal(err)
				}
				switch mode {
				case "table":
					if strings.Contains(out.String(), "TAGS") || strings.Contains(out.String(), "payments") {
						t.Fatalf("default table shows tags: %s", out.String())
					}
				case "none":
					if !strings.Contains(out.String(), "Tags:") || !strings.Contains(out.String(), "(none)") {
						t.Fatalf("missing empty tag row: %s", out.String())
					}
				case "json", "yaml":
					var decoded struct {
						Tags         map[string]string `json:"tags" yaml:"tags"`
						PlatformTags map[string]string `json:"platformTags" yaml:"platformTags"`
					}
					if mode == "json" {
						err = json.Unmarshal(out.Bytes(), &decoded)
					} else {
						err = yaml.Unmarshal(out.Bytes(), &decoded)
					}
					if err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(decoded.Tags, map[string]string{"team": "payments", "empty": "", "control": "line\nbreak"}) || !reflect.DeepEqual(decoded.PlatformTags, map[string]string{"app": "shop", "environment": "prod"}) {
						t.Fatalf("lost structured tags: %s", out.String())
					}
				default:
					// Empty detail cells end in padding, which the repository's
					// trailing-whitespace hook removes from golden files.
					lines := strings.Split(out.String(), "\n")
					for i := range lines {
						lines[i] = strings.TrimRight(lines[i], " \t")
					}
					got := strings.Join(lines, "\n")
					path := filepath.Join("testdata", "tags-"+kind+"-"+mode+".golden")
					if *updateGolden {
						if err := os.WriteFile(path, []byte(got), 0600); err != nil {
							t.Fatal(err)
						}
					}
					want, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if got != string(want) {
						t.Fatalf("got:\n%s\nwant:\n%s", got, want)
					}
				}
			})
		}
	})
}
