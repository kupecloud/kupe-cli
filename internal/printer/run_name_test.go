package printer

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/client"
)

func TestRunNameGoldens(t *testing.T) {
	// Future creation times clamp the rendered age to 0s.
	claims := []client.RunName{
		{
			Name: "shop", Hostname: "shop.kupe.run", Cluster: "east", Phase: "InUse",
			UsedBy: []client.RunNameUse{
				{Kind: "HTTPRoute", Namespace: "web", Name: "shop"},
				{Kind: "Ingress", Namespace: "store", Name: "checkout"},
			},
			CreatedAt: "2099-01-01T00:00:00Z",
		},
		{
			Name: "blog", Hostname: "blog.kupe.run", Cluster: "west", Phase: "Bound",
			CreatedAt: "2099-01-01T00:00:00Z",
		},
	}
	for _, view := range []string{"list", "get"} {
		t.Run(view, func(t *testing.T) {
			var out bytes.Buffer
			var err error
			switch view {
			case "list":
				err = PrintTable(&out, claims, RunNameColumns(), false)
			case "get":
				err = PrintDetails(&out, &claims[0], RunNameDetailColumns())
			}
			if err != nil {
				t.Fatal(err)
			}

			path := filepath.Join("testdata", "run-name-"+view+".golden")
			if *updateGolden {
				if err := os.WriteFile(path, out.Bytes(), 0600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out.Bytes(), want) {
				t.Fatalf("got:\n%s\nwant:\n%s", out.Bytes(), want)
			}
		})
	}
}
