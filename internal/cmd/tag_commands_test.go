package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/client/clienttest"
)

type tagTarget struct {
	path, args []string
	noun       string
}

var tagTargets = []tagTarget{
	{[]string{"cluster"}, []string{"web"}, "cluster"},
	{[]string{"database"}, []string{"orders"}, "database"},
	{[]string{"registry"}, nil, "registry"},
	{[]string{"app"}, []string{"shop"}, "app"},
	{[]string{"app", "env"}, []string{"shop", "prod"}, "app environment"},
	{[]string{"secret"}, []string{"credentials"}, "secret"},
	{[]string{"database", "binding"}, []string{"orders", "orders-web-owner"}, "database binding"},
	{[]string{"registry", "connection"}, []string{"web"}, "cluster connection"},
	{[]string{"job"}, []string{"nightly"}, "job"},
}

func seededTags(tags map[string]string) *clienttest.Fake {
	f := clienttest.New()
	f.ClustersByName["web"] = &client.Cluster{Name: "web", Tags: maps.Clone(tags), Version: "1.36"}
	f.JobsByName["nightly"] = &client.Job{Name: "nightly", Tags: maps.Clone(tags)}
	f.DatabasesByName["orders"] = &client.Database{Name: "orders", Tags: maps.Clone(tags)}
	f.RegistriesByName[client.RegistryName] = &client.Registry{Name: client.RegistryName, Tags: maps.Clone(tags)}
	f.AppsByName["shop"] = &client.App{Name: "shop", Tags: maps.Clone(tags)}
	f.AppEnvironmentsByApp["shop"] = map[string]*client.AppEnvironment{"prod": {App: "shop", Environment: "prod", Name: "shop-prod", Tags: maps.Clone(tags)}}
	f.Secrets["credentials"] = &client.Secret{Name: "credentials", SecretPath: "apps/shop", Tags: maps.Clone(tags), PlatformTags: map[string]string{"app": "shop", "environment": "prod"}}
	f.DatabaseBindings["orders-web-owner"] = &client.DatabaseBinding{Name: "orders-web-owner", Database: "orders", Tags: maps.Clone(tags)}
	f.RegistryBindingsByName["web"] = &client.RegistryBinding{Name: "web", Cluster: "web", Registry: client.RegistryName, Tags: maps.Clone(tags)}
	return f
}

func runTagCommand(t *testing.T, api client.Interface, args ...string) (string, string, error) {
	t.Helper()
	streams, out, errOut := cli.Test()
	flags := &cli.GlobalFlags{ConfigPath: filepath.Join(t.TempDir(), "config.yaml")}
	f := cli.NewFactory(streams, flags)
	f.Client = func() (client.Interface, error) { return api, nil }
	root := newRootCmdWithFactory(streams, flags, f)
	root.SetOut(out)
	root.SetErr(errOut)
	root.SetArgs(args)
	err := root.ExecuteContext(context.Background())
	return out.String(), errOut.String(), err
}

func (target tagTarget) command(verb string, rest ...string) []string {
	args := append([]string{}, target.path...)
	args = append(args, "tag", verb)
	args = append(args, target.args...)
	return append(args, rest...)
}

// Requests are inspected on the wire shape, so an unrelated field being added
// to an adapter's patch fails these tests even if the fake ignores that field.
func tagPatchBodies(t *testing.T, f *clienttest.Fake) []map[string]json.RawMessage {
	t.Helper()
	return tagRequestBodies(t, f.ClusterPatches, f.JobPatches, f.DatabasePatches, f.RegistryPatches, f.AppPatches, f.AppEnvironmentPatches, f.SecretPatches, f.BindingPatches, f.RegistryBindingPatches)
}
func tagRequestBodies(t *testing.T, collections ...any) []map[string]json.RawMessage {
	t.Helper()
	var bodies []map[string]json.RawMessage
	for _, collection := range collections {
		values := reflect.ValueOf(collection)
		for i := 0; i < values.Len(); i++ {
			data, err := json.Marshal(values.Index(i).Interface())
			if err != nil {
				t.Fatal(err)
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(data, &body); err != nil {
				t.Fatal(err)
			}
			bodies = append(bodies, body)
		}
	}
	return bodies
}
func assertTagPatch(t *testing.T, fake *clienttest.Fake, want map[string]string) {
	t.Helper()
	bodies := tagPatchBodies(t, fake)
	if len(bodies) != 1 || len(bodies[0]) != 1 {
		t.Fatalf("want one tags-only patch, got %v", bodies)
	}
	data, _ := json.Marshal(want)
	if string(bodies[0]["tags"]) != string(data) {
		t.Fatalf("tags = %s; want %s", bodies[0]["tags"], data)
	}
}

func TestTagCommandsMutateOnlyUserTags(t *testing.T) {
	for _, target := range tagTargets {
		t.Run(strings.Join(target.path, "/"), func(t *testing.T) {
			for _, tc := range []struct {
				verb  string
				flags []string
				want  map[string]string
			}{
				{"set", []string{"--tag", "team=payments,api", "--tag", "cost-centre=", "--tag", "expr=a=b"}, map[string]string{"old": "kept", "team": "payments,api", "cost-centre": "", "expr": "a=b"}},
				{"remove", []string{"team"}, map[string]string{"old": "kept"}},
				{"clear", nil, map[string]string{}},
			} {
				t.Run(tc.verb, func(t *testing.T) {
					before := map[string]string{"old": "kept", "team": "old"}
					fake := seededTags(before)
					args := target.command(tc.verb, tc.flags...)
					args = append(args, "-o", "json")
					out, stderr, err := runTagCommand(t, fake, args...)
					if err != nil {
						t.Fatalf("%v: %v\n%s", args, err, stderr)
					}
					assertTagPatch(t, fake, tc.want)
					var item struct {
						Tags map[string]string `json:"tags"`
					}
					if err := json.Unmarshal([]byte(out), &item); err != nil || !maps.Equal(item.Tags, tc.want) {
						t.Fatalf("rendered %s, %v; want %v", out, err, tc.want)
					}
					if stderr != "" {
						t.Fatalf("unexpected status: %s", stderr)
					}
					if before["team"] != "old" || before["old"] != "kept" {
						t.Fatal("mutated input map")
					}
					if target.noun == "cluster connection" && !strings.Contains(strings.Join(fake.Calls, "\n"), "RegistryBindings:registry") {
						t.Fatalf("wrong registry: %v", fake.Calls)
					}
				})
			}
		})
	}
}

func TestTagCommandsNoopAndMissingKeys(t *testing.T) {
	for _, target := range tagTargets {
		t.Run(strings.Join(target.path, "/"), func(t *testing.T) {
			for _, tc := range []struct {
				name, verb string
				initial    map[string]string
				flags      []string
				code       int
				message    string
			}{
				{"set unchanged", "set", map[string]string{"team": "payments"}, []string{"--tag", "team=payments"}, 0, "Tags unchanged: nothing to update.\n"},
				{"clear absent", "clear", nil, nil, 0, "Tags unchanged: nothing to update.\n"},
				{"clear empty", "clear", map[string]string{}, nil, 0, "Tags unchanged: nothing to update.\n"},
				{"remove absent", "remove", map[string]string{"old": "kept"}, []string{"old", "team"}, 4, ""},
				{"remove platform", "remove", nil, []string{"app"}, 4, ""},
				{"set missing flag", "set", nil, nil, 2, ""},
				{"set malformed", "set", nil, []string{"--tag", "a"}, 2, ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					fake := seededTags(tc.initial)
					args := target.command(tc.verb, tc.flags...)
					out, stderr, err := runTagCommand(t, fake, append(args, "-o", "json")...)
					if cli.ExitCode(err) != tc.code {
						t.Fatalf("err=%v stderr=%s", err, stderr)
					}
					if len(tagPatchBodies(t, fake)) != 0 {
						t.Fatalf("unexpected PATCH: %v", fake.Calls)
					}
					for _, call := range fake.Calls {
						if strings.HasPrefix(call, "Update") {
							t.Fatalf("unexpected update: %v", fake.Calls)
						}
					}
					if tc.code == 0 && stderr != tc.message {
						t.Fatalf("stderr=%q", stderr)
					}
					if tc.code == 4 {
						key := tc.flags[len(tc.flags)-1]
						subject := target.noun
						if len(target.args) > 0 {
							subject += " \"" + target.args[len(target.args)-1] + "\""
						}
						want := subject + " has no tag \"" + key + "\""
						if err.Error() != want || out != "" {
							t.Fatalf("err=%v out=%q; want %s", err, out, want)
						}
					}
					if tc.code == 2 && len(fake.Calls) != 0 {
						t.Fatalf("misuse made requests: %v", fake.Calls)
					}
				})
			}
		})
	}
}

func TestTagCommandsRetryRereadsAndStopsAtContention(t *testing.T) {
	for _, contention := range []bool{false, true} {
		t.Run(map[bool]string{false: "retry", true: "contention"}[contention], func(t *testing.T) {
			fake := seededTags(map[string]string{"team": "old"})
			newer := &client.App{Name: "shop", Tags: map[string]string{"team": "concurrent", "new": "kept"}}
			fake.GetAppSeq["shop"] = []*client.App{fake.AppsByName["shop"], newer}
			mismatch := &client.APIError{StatusCode: 412, Message: "etag mismatch"}
			fake.UpdateAppErrors = []error{mismatch, nil}
			if contention {
				fake.UpdateAppErrors[1] = mismatch
			}
			_, _, err := runTagCommand(t, fake, "app", "tag", "set", "shop", "--tag", "team=payments", "-o", "json")
			if !reflect.DeepEqual(fake.Calls, []string{"GetApp:shop", "UpdateApp:shop", "GetApp:shop", "UpdateApp:shop"}) {
				t.Fatalf("calls=%v", fake.Calls)
			}
			if contention {
				if !errors.Is(err, client.ErrRMWContention) || cli.ExitCode(err) != 5 {
					t.Fatalf("err=%v exit=%d", err, cli.ExitCode(err))
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				assertTagPatch(t, fake, map[string]string{"team": "payments", "new": "kept"})
			}
		})
	}
}

func TestTagCommandsWebhookMessageVerbatim(t *testing.T) {
	for _, binding := range []bool{false, true} {
		fake := seededTags(nil)
		target := tagTargets[5]
		message := `secret "credentials" is managed by app environment "prod"; tag the app environment instead`
		if binding {
			target = tagTargets[6]
			message = `database binding "orders-web-owner" is managed by app environment "prod"; tag the app environment instead`
		}
		refusal := &client.APIError{StatusCode: 400, Message: message}
		fake.UpdateSecretErr, fake.UpdateDatabaseBindingErr = refusal, refusal
		out, stderr, err := runTagCommand(t, fake, target.command("set", "--tag", "team=payments")...)
		if cli.ExitCode(err) != 2 || err.Error() != message || stderr != "Error: "+message+"\n" || out != "" {
			t.Fatalf("err=%v stdout=%q stderr=%q", err, out, stderr)
		}
	}
}

func TestTagCommandsUseLegacyRMWAdapters(t *testing.T) {
	for _, target := range []tagTarget{tagTargets[5], tagTargets[6]} {
		fake := seededTags(nil)
		spy := &tagRMWSpy{Interface: fake}
		_, _, err := runTagCommand(t, spy, target.command("set", "--tag", "team=payments", "-o", "json")...)
		if err != nil {
			t.Fatal(err)
		}
		if spy.secret+spy.binding != 1 {
			t.Fatalf("RMW helper calls: secret=%d binding=%d", spy.secret, spy.binding)
		}
	}
}

type tagRMWSpy struct {
	client.Interface
	secret, binding int
}

func (s *tagRMWSpy) UpdateSecretRMW(ctx context.Context, name string, mutate client.SecretMutator) (*client.Secret, error) {
	s.secret++
	return s.Interface.UpdateSecretRMW(ctx, name, mutate)
}
func (s *tagRMWSpy) UpdateDatabaseBindingRMW(ctx context.Context, database, name string, mutate client.DatabaseBindingMutator) (*client.DatabaseBinding, error) {
	s.binding++
	return s.Interface.UpdateDatabaseBindingRMW(ctx, database, name, mutate)
}

func TestTagCommandsRenderTagsAndValidateArguments(t *testing.T) {
	for _, target := range tagTargets {
		t.Run(target.noun, func(t *testing.T) {
			out, _, err := runTagCommand(t, seededTags(nil), target.command("set", "--tag", "team=payments")...)
			if err != nil || !strings.Contains(out, "Tags:") || !strings.Contains(out, "team=payments") {
				t.Fatalf("err=%v output=%s", err, out)
			}
			if target.noun == "secret" && !strings.Contains(out, "(platform)") {
				t.Fatalf("platform tags missing: %s", out)
			}
			for _, verb := range []string{"set", "remove", "clear"} {
				fake := seededTags(nil)
				args := target.command(verb)
				if verb == "set" {
					args = append(args, "--tag", "team=payments")
				}
				_, _, err := runTagCommand(t, fake, append(args, "--output", "jsonpath={.tags}")...)
				if cli.ExitCode(err) != 2 || len(fake.Calls) != 0 {
					t.Fatalf("invalid format: err=%v calls=%v", err, fake.Calls)
				}
			}
		})
	}
	for _, args := range [][]string{
		{"registry", "tag", "set", "registry", "--tag", "a=b"},
		{"registry", "tag", "clear", "registry"},
		{"app", "env", "tag", "set", "shop", "--tag", "a=b"},
		{"database", "binding", "tag", "clear", "orders"},
		{"secret", "tag", "remove", "credentials"},
	} {
		fake := seededTags(nil)
		_, _, err := runTagCommand(t, fake, args...)
		if cli.ExitCode(err) != 2 || len(fake.Calls) != 0 {
			t.Fatalf("args=%v err=%v calls=%v", args, err, fake.Calls)
		}
	}
	// Image-tag delete must remain in the same registry group.
	streams, _, _ := cli.Test()
	root := newRootCmd(streams, &cli.GlobalFlags{})
	c, _, err := root.Find([]string{"registry", "tag", "delete"})
	if err != nil || c.CommandPath() != "kupe registry tag delete" {
		t.Fatalf("image tag delete missing: %v %v", c, err)
	}
}

func TestTagCreateFlagsReachEveryRequest(t *testing.T) {
	const image = "ghcr.io/kupecloud/hello-kupe@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	for _, tc := range []struct {
		noun string
		args []string
	}{
		{"cluster", []string{"cluster", "create", "web", "--cpu-limit", "2", "--memory-limit", "8Gi", "--storage-limit", "50Gi", "--wait=false"}},
		{"database", []string{"database", "create", "orders", "--cpu", "250m", "--memory", "512Mi", "--storage", "5Gi", "--wait=false"}},
		{"registry", []string{"registry", "create", "--wait=false"}},
		{"job", []string{"job", "create", "nightly", "--cluster", "prod", "--namespace", "reports", "--image", image, "--wait=false"}},
		{"app", []string{"app", "create", "shop"}},
		{"app environment", []string{"app", "env", "create", "shop", "prod", "--cluster", "web", "--image", image, "--port", "8080", "--wait=false"}},
		{"secret", []string{"secret", "create", "credentials", "--path", "apps/shop", "--wait=false"}},
		{"database binding", []string{"database", "binding", "add", "parent", "--cluster", "web", "--namespace", "default", "--role", "owner", "--wait=false"}},
		{"cluster connection", []string{"registry", "connect", "web", "--wait=false"}},
	} {
		t.Run(tc.noun, func(t *testing.T) {
			for _, malformed := range []bool{false, true} {
				fake := clienttest.New()
				fake.DatabasesByName["parent"] = &client.Database{Name: "parent"}
				if tc.noun == "cluster connection" {
					fake.RegistriesByName[client.RegistryName] = &client.Registry{Name: client.RegistryName}
				}
				args := append([]string{}, tc.args...)
				if malformed {
					args = append(args, "--tag", "a")
				} else {
					args = append(args, "--tag", "team=payments,api", "--tag", "cost-centre=", "--tag", "expr=a=b")
				}
				out, stderr, err := runTagCommand(t, fake, append(args, "-o", "json")...)
				if malformed {
					if cli.ExitCode(err) != 2 || err.Error() != "use --tag key=value (value may be empty: key=)" || len(fake.Calls) != 0 {
						t.Fatalf("err=%v calls=%v", err, fake.Calls)
					}
					continue
				}
				if err != nil {
					t.Fatalf("err=%v stderr=%s", err, stderr)
				}
				bodies := tagRequestBodies(t, fake.ClusterCreates, fake.JobCreates, fake.DatabaseCreates, fake.RegistryCreates, fake.AppCreates, fake.AppEnvironmentCreates, fake.SecretCreates, fake.BindingCreates, fake.RegistryBindingCreates)
				if len(bodies) != 1 || string(bodies[0]["tags"]) != `{"cost-centre":"","expr":"a=b","team":"payments,api"}` {
					t.Fatalf("requests=%v", bodies)
				}
				var rendered struct {
					Tags map[string]string `json:"tags"`
				}
				if err := json.Unmarshal([]byte(out), &rendered); err != nil || rendered.Tags["team"] != "payments,api" {
					t.Fatalf("rendered=%s err=%v", out, err)
				}
			}
			// The resource noun is explicit in create help on every command.
			streams, _, _ := cli.Test()
			root := newRootCmd(streams, &cli.GlobalFlags{})
			command, _, err := root.Find(tc.args)
			if err != nil {
				t.Fatal(err)
			}
			flag := command.Flags().Lookup("tag")
			want := "Tag to set on the new " + tc.noun + ": key=value; repeat for more"
			if flag == nil || flag.Usage != want || flag.Value.Type() != "stringArray" {
				t.Fatalf("tag flag=%v; want %q", flag, want)
			}
		})
	}
}

func TestTagCommandsRecheckAfterConcurrentEdit(t *testing.T) {
	for _, remove := range []bool{false, true} {
		fake := seededTags(map[string]string{"team": "old"})
		newer := &client.App{Name: "shop", Tags: map[string]string{"team": "payments"}}
		verb, rest := "set", []string{"--tag", "team=payments"}
		if remove {
			newer.Tags = nil
			verb, rest = "remove", []string{"team"}
		}
		first := fake.AppsByName["shop"]
		fake.GetAppSeq["shop"] = []*client.App{first, newer}
		fake.UpdateAppErrors = []error{&client.APIError{StatusCode: 412}, nil}
		out, stderr, err := runTagCommand(t, fake, tagTargets[3].command(verb, append(rest, "-o", "json")...)...)
		if !reflect.DeepEqual(fake.Calls, []string{"GetApp:shop", "UpdateApp:shop", "GetApp:shop"}) {
			t.Fatalf("calls=%v", fake.Calls)
		}
		if len(fake.AppPatches) != 0 || first.Tags["team"] != "old" {
			t.Fatal("failed write mutated the reviewed map")
		}
		if remove {
			if cli.ExitCode(err) != 4 || err.Error() != `app "shop" has no tag "team"` || out != "" {
				t.Fatalf("err=%v stdout=%s", err, out)
			}
		} else if err != nil || stderr != "Tags unchanged: nothing to update.\n" || !strings.Contains(out, "payments") {
			t.Fatalf("err=%v stdout=%s stderr=%s", err, out, stderr)
		}
	}
}
