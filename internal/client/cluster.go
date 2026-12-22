package client

// Cluster is the API response shape for a managed cluster. Field names
// mirror kupe-api's transformCluster output — see
// kupe-api/internal/server/handler_cluster.go.
type Cluster struct {
	Tags         map[string]string `json:"tags" yaml:"tags"`
	PlatformTags map[string]string `json:"platformTags,omitempty" yaml:"platformTags,omitempty"`
	Name         string            `json:"name" yaml:"name"`
	DisplayName  string            `json:"displayName" yaml:"displayName"`
	Type         string            `json:"type" yaml:"type"`
	Version      string            `json:"version" yaml:"version"`
	Resources    *ClusterResource  `json:"resources,omitempty" yaml:"resources,omitempty"`
	Alerts       any               `json:"alerts,omitempty" yaml:"alerts,omitempty"`
	// HighAvailability is the requested HA state. status.HAConfigured + status.HAEnabledAt
	// describe the operational reality.
	HighAvailability bool           `json:"highAvailability,omitempty" yaml:"highAvailability,omitempty"`
	Status           *ClusterStatus `json:"status,omitempty" yaml:"status,omitempty"`
	// Generation is metadata.generation — bumps by 1 on every spec mutation.
	// Pair it with status.observedGeneration to know when the operator has
	// reconciled a PATCH; required because in-place updates (resource limit
	// bumps) don't transition phase, so phase alone isn't a convergence signal.
	Generation      int64  `json:"generation,omitempty" yaml:"generation,omitempty"`
	ResourceVersion string `json:"resourceVersion" yaml:"resourceVersion"`
	CreatedAt       string `json:"createdAt" yaml:"createdAt"`
	// Warnings is the advisory list kupe-api attaches to successful create/
	// update responses (currently only POST /clusters). Empty slice when
	// there are no advisories; we intentionally don't tag this with
	// `omitempty` so unmarshalling an empty array is a no-op without
	// dropping the field from the receive-side decode. This field is
	// receive-only — request types (CreateClusterRequest) don't carry it,
	// so callers can't accidentally send warnings back.
	Warnings []Warning `json:"warnings" yaml:"warnings,omitempty"`
}

// Warning is one advisory entry returned alongside a successful response.
// Today only POST /clusters emits these (HA_K8S_VERSION_RETIRING etc.) but
// the shape is shared with the structured error envelope so future endpoints
// can reuse it.
type Warning struct {
	Code     string `json:"code" yaml:"code"`
	Severity string `json:"severity" yaml:"severity"`
	Message  string `json:"message" yaml:"message"`
	Field    string `json:"field,omitempty" yaml:"field,omitempty"`
}

// ClusterResource is the tenant-facing resource envelope. Quantities follow
// Kubernetes resource-quantity syntax (see
// kupe-control-operator/api/v1alpha1/managedcluster_types.go for the regex).
type ClusterResource struct {
	CPU     string `json:"cpu,omitempty" yaml:"cpu,omitempty"`
	Memory  string `json:"memory,omitempty" yaml:"memory,omitempty"`
	Storage string `json:"storage,omitempty" yaml:"storage,omitempty"`
}

// ClusterStatus mirrors the observed state published by the operator. Phase
// values: Pending | Provisioning | Running | Upgrading | Degraded | Terminating.
type ClusterStatus struct {
	// ObservedGeneration is the metadata.generation the operator last
	// reconciled. Compare against Cluster.Generation to know whether a
	// recent PATCH has been applied.
	ObservedGeneration int64  `json:"observedGeneration,omitempty" yaml:"observedGeneration,omitempty"`
	Phase              string `json:"phase,omitempty" yaml:"phase,omitempty"`
	KubernetesVersion  string `json:"kubernetesVersion,omitempty" yaml:"kubernetesVersion,omitempty"`
	Endpoint           string `json:"endpoint,omitempty" yaml:"endpoint,omitempty"`
	// VersionEndOfSupport is the YYYY-MM-DD end-of-support date of the
	// cluster's Kubernetes minor. Empty when none is set.
	VersionEndOfSupport string `json:"versionEndOfSupport,omitempty" yaml:"versionEndOfSupport,omitempty"`
	// Conditions are the operator's status conditions. The CLI reads
	// VersionEndOfSupport (reason + message) from them.
	Conditions []ClusterCondition `json:"conditions,omitempty" yaml:"conditions,omitempty"`
	// AutomaticUpgrade is the scheduled move to the next Kubernetes minor at
	// end of support. Nil when none is scheduled.
	AutomaticUpgrade *ClusterAutomaticUpgrade `json:"automaticUpgrade,omitempty" yaml:"automaticUpgrade,omitempty"`
	// HAConfigured is true once the operator has confirmed both 3/3 apiserver
	// replicas AND 3/3 deployed-etcd replicas are Ready. Etcd readiness is
	// required because the OSS deployed-etcd path runs etcd in its own
	// StatefulSet — quorum loss with healthy apiserver pods still blocks
	// writes. HAEnabledAt is the moment that happened (billing anchor).
	HAConfigured bool   `json:"haConfigured,omitempty" yaml:"haConfigured,omitempty"`
	HAEnabledAt  string `json:"haEnabledAt,omitempty" yaml:"haEnabledAt,omitempty"`
	// HAPhase is the consumer-friendly HA rollup. One of pending,
	// ha-healthy, ha-degraded, ha-unavailable. Empty for non-HA clusters.
	HAPhase string `json:"haPhase,omitempty" yaml:"haPhase,omitempty"`
	// HAReplicasReady / HAReplicasDesired surface the apiserver "N of M" pair
	// used by the printer for `cluster list` / `cluster get` display.
	HAReplicasReady   int32 `json:"haReplicasReady,omitempty" yaml:"haReplicasReady,omitempty"`
	HAReplicasDesired int32 `json:"haReplicasDesired,omitempty" yaml:"haReplicasDesired,omitempty"`
	// HAEtcdReplicasReady / HAEtcdReplicasDesired surface the deployed-etcd
	// "N of M" pair. In the OSS deployed-etcd path etcd runs in its own
	// StatefulSet; a 3/3 CP with a 2/3 etcd is still degraded because
	// etcd quorum loss takes writes offline.
	HAEtcdReplicasReady   int32 `json:"haEtcdReplicasReady,omitempty" yaml:"haEtcdReplicasReady,omitempty"`
	HAEtcdReplicasDesired int32 `json:"haEtcdReplicasDesired,omitempty" yaml:"haEtcdReplicasDesired,omitempty"`
}

// ClusterAutomaticUpgrade is status.automaticUpgrade. The fields carry no
// omitempty so -o json / yaml print them as received.
type ClusterAutomaticUpgrade struct {
	From string `json:"from" yaml:"from"`
	To   string `json:"to" yaml:"to"`
	// At is the earliest time the upgrade can start (RFC 3339).
	At string `json:"at" yaml:"at"`
	// Paused is true while automatic upgrades are paused; At may then not apply.
	Paused bool `json:"paused" yaml:"paused"`
}

// ClusterCondition is one entry of status.conditions.
type ClusterCondition struct {
	Type               string `json:"type" yaml:"type"`
	Status             string `json:"status,omitempty" yaml:"status,omitempty"`
	Reason             string `json:"reason,omitempty" yaml:"reason,omitempty"`
	Message            string `json:"message,omitempty" yaml:"message,omitempty"`
	LastTransitionTime string `json:"lastTransitionTime,omitempty" yaml:"lastTransitionTime,omitempty"`
}

// ConditionVersionEndOfSupport is the condition type the operator sets for
// the Kubernetes end-of-support state.
const ConditionVersionEndOfSupport = "VersionEndOfSupport"

// CreateClusterRequest is the POST body.
type CreateClusterRequest struct {
	Tags             map[string]string `json:"tags,omitempty"`
	Name             string            `json:"name"`
	DisplayName      string            `json:"displayName,omitempty"`
	Type             string            `json:"type"`
	Version          string            `json:"version,omitempty"`
	Resources        *ClusterResource  `json:"resources,omitempty"`
	Alerts           any               `json:"alerts,omitempty"`
	HighAvailability bool              `json:"highAvailability,omitempty"`
}

// PatchClusterRequest is the PATCH body — all fields optional; only the
// populated ones are sent to the server. HA is intentionally absent —
// it's a create-time-only setting in v1 (see cluster create
// --high-availability); both directions of the toggle are rejected by
// the operator with HA_ENABLE_ON_EXISTING_UNSUPPORTED /
// HA_DISABLE_UNSUPPORTED.
type PatchClusterRequest struct {
	Tags      *map[string]string `json:"tags,omitempty"`
	Version   *string            `json:"version,omitempty"`
	Resources *ClusterResource   `json:"resources,omitempty"`
	Alerts    any                `json:"alerts,omitempty"`
}

// Phase helper constants for waiter comparisons. Defined alongside the
// types they describe so command code doesn't have to stringify. Database
// bindings use Pending, Ready and Failed; database backups Pending,
// Running, Completed, Failed and Deleting.
const (
	PhasePending      = "Pending"
	PhaseProvisioning = "Provisioning"
	PhaseRunning      = "Running"
	PhaseUpgrading    = "Upgrading"
	PhaseDegraded     = "Degraded"
	PhaseTerminating  = "Terminating"
	PhaseReady        = "Ready"
	PhaseFailed       = "Failed"
	PhaseCompleted    = "Completed"
	PhaseDeleting     = "Deleting"
)
