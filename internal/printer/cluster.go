package printer

import (
	"time"

	"github.com/kupecloud/kupe-cli/internal/client"
	"github.com/kupecloud/kupe-cli/internal/ux"
)

// Cluster renders clusters.
var Cluster = Resource[client.Cluster]{
	Columns:       clusterColumns,
	DetailColumns: clusterDetailColumns,
	Name:          func(c *client.Cluster) string { return c.Name },
}

// clusterColumns returns the column specs for rendering clusters. colorEnabled
// controls whether the PHASE cell is ANSI-coloured; it comes from the
// IOStreams the command's factory handed down.
func clusterColumns(colorEnabled bool) Columns {
	return Columns{
		{Name: "NAME", Get: func(v any) string { return cluster(v).Name }},
		{Name: "TYPE", Get: func(v any) string { return cluster(v).Type }},
		{Name: "VERSION", Get: func(v any) string { return clusterVersionDisplay(cluster(v)) }},
		{Name: "PHASE", Get: func(v any) string {
			return ux.ColorPhase(phaseOf(cluster(v)), colorEnabled)
		}},
		{Name: "HA", Get: func(v any) string { return haDisplay(cluster(v)) }},
		{Name: "CPU", Get: func(v any) string { return resourceOf(cluster(v)).CPU }},
		{Name: "MEM", Get: func(v any) string { return resourceOf(cluster(v)).Memory }},
		{Name: "AGE", Get: func(v any) string { return ageFromRFC3339(cluster(v).CreatedAt) }},
		{Name: "ENDPOINT", Wide: true, Get: func(v any) string { return statusOf(cluster(v)).Endpoint }},
		{Name: "K8S-VERSION", Wide: true, Get: func(v any) string { return statusOf(cluster(v)).KubernetesVersion }},
		{Name: "STORAGE", Wide: true, Get: func(v any) string { return resourceOf(cluster(v)).Storage }},
		tagsColumn(true, func(v any) (map[string]string, map[string]string) { return cluster(v).Tags, cluster(v).PlatformTags }),
	}
}

// clusterDetailColumns is the column list used by PrintDetails for
// `kupe cluster get`. Returns fields in a key:value layout rather than a
// table. Wide entries from clusterColumns are always shown in details view.
func clusterDetailColumns(colorEnabled bool) Columns {
	cols := Columns{
		{Name: "Name", Get: func(v any) string { return cluster(v).Name }},
		{Name: "Display Name", Get: func(v any) string {
			if d := cluster(v).DisplayName; d != "" {
				return d
			}
			return cluster(v).Name
		}},
		{Name: "Type", Get: func(v any) string { return cluster(v).Type }},
		{Name: "Version", Get: func(v any) string { return clusterVersionDisplay(cluster(v)) }},
		{Name: "Phase", Get: func(v any) string {
			return ux.ColorPhase(phaseOf(cluster(v)), colorEnabled)
		}},
		{Name: "High Availability", Get: func(v any) string { return haDetailDisplay(cluster(v)) }},
		{Name: "Version Support", OmitEmpty: true, Get: func(v any) string { return versionSupportDisplay(cluster(v)) }},
		{Name: "Automatic Upgrade", OmitEmpty: true, Get: func(v any) string { return automaticUpgradeDisplay(cluster(v)) }},
		{Name: "Endpoint", Get: func(v any) string { return statusOf(cluster(v)).Endpoint }},
		{Name: "CPU", Get: func(v any) string { return resourceOf(cluster(v)).CPU }},
		{Name: "Memory", Get: func(v any) string { return resourceOf(cluster(v)).Memory }},
		{Name: "Storage", Get: func(v any) string { return resourceOf(cluster(v)).Storage }},
		{Name: "Created", Get: func(v any) string { return createdWithAge(cluster(v).CreatedAt) }},
		tagsColumn(false, func(v any) (map[string]string, map[string]string) { return cluster(v).Tags, cluster(v).PlatformTags }),
	}
	return cols
}

// haDisplay renders the compact HA cell for `cluster list`. Prefers the
// operator's haPhase rollup when present; falls back to inferring from
// haConfigured + phase for older operator versions that don't populate
// haPhase yet. Vocabulary deliberately matches the console's HA chip so
// users see the same label across surfaces:
//   - HA not requested → "off"
//   - haPhase=pending → "pending"
//   - haPhase=ha-healthy → "healthy (N/M)"
//   - haPhase=ha-degraded → "degraded (N/M)"      // quorum present, API serving
//   - haPhase=ha-unavailable → "degraded (N/M)"   // quorum lost; detail line spells it out
//
// Both ha-degraded and ha-unavailable render as "degraded" in the compact
// view — "degraded" is the standard K8s/SRE term for "needs attention".
// The operational distinction (redundancy reduced vs quorum lost) lives
// in the `cluster get` detail line, which has room to carry it.
func haDisplay(c *client.Cluster) string {
	if c == nil || !c.HighAvailability {
		return "off"
	}
	st := statusOf(c)
	switch st.HAPhase {
	case "ha-healthy":
		return "healthy " + haReadyCount(st)
	case "ha-degraded", "ha-unavailable":
		return "degraded " + haReadyCount(st)
	case "pending":
		return "pending"
	}
	// Fallback for older operators that don't populate haPhase.
	if !st.HAConfigured {
		return "pending"
	}
	if st.Phase != client.PhaseRunning {
		return "degraded"
	}
	return "healthy"
}

// haDetailDisplay is the expanded HA line for `cluster get`. Uses the same
// "healthy/degraded/pending" vocabulary as the list view, then appends
// the operational context that distinguishes ha-degraded from
// ha-unavailable (and the billing-anchor timestamp so tenants can self-
// serve "when did HA charging start for this cluster?" without grepping
// invoice lines).
func haDetailDisplay(c *client.Cluster) string {
	if c == nil || !c.HighAvailability {
		return "off"
	}
	st := statusOf(c)
	switch st.HAPhase {
	case "ha-healthy":
		return "healthy " + haReadyCount(st) + ", enabled at " + st.HAEnabledAt
	case "ha-degraded":
		return "degraded " + haReadyCount(st) + ", API still serving, enabled at " + st.HAEnabledAt
	case "ha-unavailable":
		return "degraded " + haReadyCount(st) + ", API not serving, enabled at " + st.HAEnabledAt
	case "pending":
		return "pending (waiting for 3/3 control plane and datastore replicas to be ready)"
	}
	// Fallback for older operators that don't populate haPhase.
	switch {
	case !st.HAConfigured:
		return "pending (waiting for 3/3 replicas to be ready)"
	case st.Phase != client.PhaseRunning:
		return "degraded, enabled at " + st.HAEnabledAt
	default:
		return "healthy, enabled at " + st.HAEnabledAt
	}
}

// haReadyCount returns a parenthesised N-of-M suffix from the replica
// counts. Empty when desired is zero (older operators that don't populate
// counts). When CP and etcd readiness agree the format collapses to a
// single "(N/M)" pair; otherwise both tiers are labelled so operators can
// tell at a glance which side is degraded — important because the OSS
// deployed-etcd path can leave the apiserver replicas healthy while etcd
// has lost quorum (writes blocked) or vice versa.
func haReadyCount(st client.ClusterStatus) string {
	if st.HAReplicasDesired == 0 && st.HAEtcdReplicasDesired == 0 {
		return ""
	}
	// Older operators that haven't been redeployed yet only emit the CP
	// counts. Fall back to the single-pair format so the output stays
	// readable across the version skew window.
	if st.HAEtcdReplicasDesired == 0 {
		return "(" + itoaSuffix(int(st.HAReplicasReady), "/") + itoaSuffix(int(st.HAReplicasDesired), ")")
	}
	if st.HAReplicasReady == st.HAEtcdReplicasReady && st.HAReplicasDesired == st.HAEtcdReplicasDesired {
		return "(" + itoaSuffix(int(st.HAReplicasReady), "/") + itoaSuffix(int(st.HAReplicasDesired), ")")
	}
	return "(cp " + itoaSuffix(int(st.HAReplicasReady), "/") + itoaSuffix(int(st.HAReplicasDesired), ", datastore ") +
		itoaSuffix(int(st.HAEtcdReplicasReady), "/") + itoaSuffix(int(st.HAEtcdReplicasDesired), ")")
}

// versionSupportDisplay is the `cluster get` Kubernetes support line (see
// versionSupportText).
func versionSupportDisplay(c *client.Cluster) string {
	st := statusOf(c)
	reason, message := "", ""
	for i := range st.Conditions {
		if st.Conditions[i].Type == client.ConditionVersionEndOfSupport {
			reason, message = st.Conditions[i].Reason, st.Conditions[i].Message
			break
		}
	}
	return versionSupportText(st.VersionEndOfSupport, reason, message, "cluster", false)
}

// versionSupportText is the "Version Support" line `cluster get` and
// `database get` share, built from the structured end-of-support date and
// the VersionEndOfSupport condition's reason. For clusters the message is
// used only for the Unsupported reason, which carries no date, and noun is
// what to upgrade. preferMessage (databases) shows the operator's message
// for EndOfSupportApproaching and EndOfSupportReached instead, since what
// the tenant can do depends on whether the platform offers major upgrades;
// with no message it falls back to the date alone, with no advice. Empty
// when neither the date nor a known reason is set (a database's
// EndOfSupportUnknown), so the row is left out.
func versionSupportText(date, reason, message, noun string, preferMessage bool) string {
	if preferMessage && (reason == "EndOfSupportApproaching" || reason == "EndOfSupportReached") {
		return endOfSupportMessage(date, reason, message)
	}
	switch reason {
	case "EndOfSupportReached":
		if date != "" {
			return "ended " + date + ": upgrade the " + noun + " to a newer version"
		}
		return "ended: upgrade the " + noun + " to a newer version"
	case "EndOfSupportApproaching":
		if date != "" {
			return "ends " + date + ": upgrade the " + noun + " before then"
		}
		return "end of support approaching: upgrade the " + noun + " before it ends"
	case "Unsupported":
		if message != "" {
			return message
		}
		return "no longer supported"
	case "Supported":
		if date != "" {
			return "supported until " + date
		}
		return "supported"
	}
	if date != "" {
		return "ends " + date
	}
	return ""
}

// endOfSupportMessage is the operator's message for a notice or an ended
// support, or the neutral "ends DATE" / "ended DATE" when it sent none.
func endOfSupportMessage(date, reason, message string) string {
	if message != "" {
		return message
	}
	switch {
	case reason == "EndOfSupportReached" && date != "":
		return "ended " + date
	case reason == "EndOfSupportReached":
		return "ended"
	case date != "":
		return "ends " + date
	}
	return "end of support approaching"
}

// automaticUpgradeDisplay is the `cluster get` line for a scheduled minor
// upgrade, always in UTC. Empty when none is scheduled, when it is paused, and
// when the version or time cannot be read, so no wrong date is printed.
func automaticUpgradeDisplay(c *client.Cluster) string {
	up := statusOf(c).AutomaticUpgrade
	if up == nil || up.Paused || up.To == "" {
		return ""
	}
	at, err := time.Parse(time.RFC3339, up.At)
	if err != nil {
		return ""
	}
	return "to " + up.To + " on or after " + at.UTC().Format("2006-01-02 15:04") + " UTC"
}

func cluster(v any) *client.Cluster { return rowOf[client.Cluster](v) }

func phaseOf(c *client.Cluster) string {
	if c == nil || c.Status == nil {
		return ""
	}
	return c.Status.Phase
}

func statusOf(c *client.Cluster) client.ClusterStatus { return valueOf(c.Status) }

// clusterVersionDisplay is the Version column and detail field: the
// requested minor, with the running one when it differs (versionDisplay).
func clusterVersionDisplay(c *client.Cluster) string {
	return versionDisplay(c.Version, statusOf(c).KubernetesVersion, "")
}

func resourceOf(c *client.Cluster) client.ClusterResource { return valueOf(c.Resources) }

// ageFromRFC3339 renders a create-timestamp as a compact "12d", "3h", "45m",
// "30s" string. Matches kubectl's convention roughly — we don't go below
// seconds and don't bother with plural forms.
func ageFromRFC3339(ts string) string {
	if ts == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ""
	}
	return shortDuration(time.Since(t))
}

func shortDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Seconds())
	switch {
	case sec < 60:
		return itoaSuffix(sec, "s")
	case sec < 3600:
		return itoaSuffix(sec/60, "m")
	case sec < 86400:
		return itoaSuffix(sec/3600, "h")
	default:
		return itoaSuffix(sec/86400, "d")
	}
}

func itoaSuffix(n int, suffix string) string {
	// Avoid strconv for this hot path? No, it's not hot. Use fmt.Sprintf? No,
	// keep it simple and zero-alloc via byte builder.
	if n == 0 {
		return "0" + suffix
	}
	buf := make([]byte, 0, 4)
	for n > 0 {
		buf = append([]byte{byte('0' + n%10)}, buf...)
		n /= 10
	}
	return string(buf) + suffix
}
