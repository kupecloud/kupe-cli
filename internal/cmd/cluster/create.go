package cluster

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/kupecloud/kupe-cli/internal/cli"
	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/cmd/cmdutil"
	"github.com/kupecloud/kupe-cli/internal/printer"
)

type createOpts struct {
	tags             []string
	displayName      string
	version          string
	cpu              string
	memory           string
	storage          string
	highAvailability bool
	wait             bool
	waitTimeout      time.Duration
	output           string
}

func newCreateCmd(f *cli.Factory) *cobra.Command {
	opts := &createOpts{wait: true, waitTimeout: 30 * time.Minute}

	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a new cluster",
		Long: `Submit a new cluster to kupe-api and (by default) wait for it to
reach the Running phase. Pass --wait=false to return immediately with just
the resource name, for scripts that spin up many clusters in parallel.

--cpu-limit, --memory-limit, and --storage-limit are required. They cap the
resources your workloads on this cluster can consume; usage counts against
your tenant's pool. Run "kupe plan list" to see the pool your plan grants.`,
		Args: cobra.ExactArgs(1),
		Example: `  # Smallest viable cluster, wait for Running
  kupe cluster create prod --cpu-limit 2 --memory-limit 8Gi --storage-limit 50Gi

  # Specific version, fire-and-forget
  kupe cluster create ci-$GITHUB_SHA \
    --version 1.36 \
    --cpu-limit 2 --memory-limit 8Gi --storage-limit 50Gi \
    --wait=false`,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			// Pre-flight client-side validation. Catches the common new-user
			// missteps (no resources, wrong unit format) before we round-
			// trip to the API and turn a webhook denial into a friendly
			// flag-shaped error. Server-side validation still runs — this
			// is a faster, more specific UX layer on top of it.
			if err := validateCreateOpts(opts); err != nil {
				return err
			}

			fmtp, err := printer.Resolve(f, opts.output)
			if err != nil {
				return err
			}
			tags, err := cmdutil.ParseTagFlags(opts.tags)
			if err != nil {
				return err
			}
			api, err := f.Client()
			if err != nil {
				return err
			}

			// displayName is DEPRECATED: the ManagedCluster CRD has no such
			// field (the cluster name is the identifier) and kupe-api ≥ v1.5.2
			// accepts and ignores it. Older kupe-api releases still require a
			// non-empty value, so keep sending NAME as the fallback for
			// compatibility; the flag itself is hidden/deprecated.
			displayName := opts.displayName
			if displayName == "" {
				displayName = name
			}
			// Type is always "shared" for now — dedicated isn't supported by
			// the operator (CLUSTER_DEDICATED_UNSUPPORTED). The field stays
			// on the wire so a future re-introduction (likely under a
			// different shape, e.g. a node-pool reference) doesn't require
			// a wire-format change here.
			req := client.CreateClusterRequest{Tags: tags,
				Name:             name,
				DisplayName:      displayName,
				Type:             "shared",
				Version:          opts.version,
				HighAvailability: opts.highAvailability,
			}
			if r := resourceRequest(opts.cpu, opts.memory, opts.storage); r != nil {
				req.Resources = r
			}

			// HA pre-create message: surface the hourly charge + "billed from
			// 3/3 ready" so users see the commitment before the cluster goes
			// live, not after the first invoice. Printed to ErrOut so it doesn't
			// pollute -o json/yaml output.
			if opts.highAvailability {
				fmt.Fprintf(f.IOStreams.ErrOut,
					"Creating %q with HA control plane.\n"+
						"HA adds an hourly charge to your bill. It accrues from when 3/3 replicas are ready, not from cluster creation.\n\n",
					name)
			}

			item, err := CreateAndWait(cmd.Context(), f.IOStreams, api, req, opts.wait, opts.waitTimeout)
			if err != nil {
				return err
			}
			return printer.Cluster.One(f.IOStreams, fmtp, item)
		},
	}

	cmdutil.AddTagFlag(cmd, &opts.tags, "cluster")
	cmd.Flags().StringVar(&opts.displayName, "display-name", "", "Deprecated and ignored: the cluster NAME is its display name")
	_ = cmd.Flags().MarkDeprecated("display-name", "clusters have no separate display name; the NAME is used everywhere")
	cmd.Flags().StringVar(&opts.version, "version", "", "Kubernetes minor version (e.g. 1.36). Defaults to the platform default if unset.")
	cmd.Flags().StringVar(&opts.cpu, "cpu-limit", "", "CPU limit for the cluster (e.g. 2, 500m)")
	cmd.Flags().StringVar(&opts.memory, "memory-limit", "", "Memory limit for the cluster (e.g. 8Gi, 512Mi)")
	cmd.Flags().StringVar(&opts.storage, "storage-limit", "", "Storage limit for the cluster (e.g. 50Gi)")
	cmd.Flags().BoolVar(&opts.highAvailability, "high-availability", false, "Provision a 3-replica HA control plane, on plans that include it. Adds an hourly charge.")
	// --ha is a short alias people will reach for in shell prompts. Hidden so
	// it doesn't crowd --help; documented in the --high-availability flag help.
	cmd.Flags().BoolVar(&opts.highAvailability, "ha", false, "Alias for --high-availability")
	_ = cmd.Flags().MarkHidden("ha")
	cmd.Flags().BoolVar(&opts.wait, "wait", true, "Wait for the cluster to reach Running before returning")
	cmd.Flags().DurationVar(&opts.waitTimeout, "wait-timeout", 30*time.Minute, "Give up after this long")
	cmd.Flags().StringVarP(&opts.output, "output", "o", "", printer.OutputHelpGet)
	return cmd
}

// resourceRequest returns a ClusterResource pointer if any of cpu/memory/
// storage were set, otherwise nil so the API receives a null field and
// applies the plan default.
func resourceRequest(cpu, memory, storage string) *client.ClusterResource {
	if cpu == "" && memory == "" && storage == "" {
		return nil
	}
	return &client.ClusterResource{CPU: cpu, Memory: memory, Storage: storage}
}

// validateCreateOpts runs the same checks the operator's admission webhook
// runs, so the user sees flag-shaped errors instead of K8s field paths. The
// webhook is still authoritative — this is purely a UX shortcut.
//
// --storage-limit is required client-side even though the webhook doesn't
// enforce it: when the operator sees empty storage it sets the namespace
// ResourceQuota's requests.storage to 0, and the vcluster's 5Gi data PVC
// then fails to provision. The user observes this as a "Provisioning
// forever" cluster with no obvious error in the ManagedCluster status.
// Catching it here turns silent failure into a loud "you forgot
// --storage-limit" before the API call.
func validateCreateOpts(opts *createOpts) error {
	return cmdutil.ValidateQuantities(0, quantityFlags(opts.cpu, opts.memory, opts.storage, true)...)
}

// quantityFlags are the cluster's resource flags, required on create and
// optional on update. Clusters have no length cap on a quantity.
func quantityFlags(cpu, memory, storage string, required bool) []cmdutil.QuantityFlag {
	return []cmdutil.QuantityFlag{
		{Name: "--cpu-limit", Value: cpu, CPU: true, Required: required, Example: "2"},
		{Name: "--memory-limit", Value: memory, Required: required, Example: "8Gi"},
		{Name: "--storage-limit", Value: storage, Required: required, Example: "50Gi"},
	}
}

// CreateAndWait shares cluster creation, refusal handling and convergence with
// flows that create a cluster before creating another resource. A nil Resources
// request leaves sizing to the platform defaults.
func CreateAndWait(ctx context.Context, streams *cli.IOStreams, api client.Interface, req client.CreateClusterRequest, wait bool, timeout time.Duration) (*client.Cluster, error) {
	created, _, err := api.Clusters().Create(ctx, req)
	if err != nil {
		return nil, translateClusterErr(err, req.Name)
	}
	if created == nil {
		return nil, cli.New(cli.ExitUnavailable, "cluster create returned no cluster; inspect it before retrying")
	}
	for _, warning := range created.Warnings {
		fmt.Fprintf(streams.ErrOut, "⚠ %s\n", warning.Message)
	}
	if !wait {
		return created, nil
	}
	final, err := service.WaitForPhase(ctx, streams, api, req.Name, client.PhaseRunning, timeout)
	if err != nil {
		return created, cmdutil.MapWaitErr(err, "cluster", req.Name, "create")
	}
	if final == nil {
		final = created
	}
	return final, nil
}
