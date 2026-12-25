package client

import (
	"context"
	"net/http"
)

// RunName is a tenant's claim on a kupe.run hostname.
type RunName struct {
	Name       string       `json:"name" yaml:"name"`
	Hostname   string       `json:"hostname" yaml:"hostname"`
	Cluster    string       `json:"cluster" yaml:"cluster"`
	Phase      string       `json:"phase" yaml:"phase"`
	UsedBy     []RunNameUse `json:"usedBy" yaml:"usedBy"`
	ReleasedAt string       `json:"releasedAt,omitempty" yaml:"releasedAt,omitempty"`
	CreatedAt  string       `json:"createdAt" yaml:"createdAt"`
}

// RunNameUse identifies an object using a run name.
type RunNameUse struct {
	Kind      string `json:"kind" yaml:"kind"`
	Namespace string `json:"namespace" yaml:"namespace"`
	Name      string `json:"name" yaml:"name"`
}

// RunNameAvailability is the response from the availability endpoint.
type RunNameAvailability struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Reason    string `json:"reason"`
}

// CreateRunNameRequest claims a name on a cluster.
type CreateRunNameRequest struct {
	Name    string `json:"name"`
	Cluster string `json:"cluster"`
}

// PatchRunNameRequest moves a claim to a cluster.
type PatchRunNameRequest struct {
	Cluster string `json:"cluster"`
}

func (c *Client) runNames() resource[RunName, CreateRunNameRequest, PatchRunNameRequest] {
	return newResource[RunName, CreateRunNameRequest, PatchRunNameRequest](c, "run-names")
}

// CheckRunName reports whether the name is available to the current tenant.
func (c *Client) CheckRunName(ctx context.Context, name string) (*RunNameAvailability, error) {
	var availability RunNameAvailability
	_, err := c.request(ctx, http.MethodGet, c.tenantPath("run-names", name, "availability"), nil, &availability)
	if err != nil {
		return nil, err
	}
	return &availability, nil
}

// ListRunNames returns the tenant's run names.
func (c *Client) ListRunNames(ctx context.Context) ([]RunName, error) {
	return c.runNames().List(ctx)
}

// GetRunName returns a run name and its ETag.
func (c *Client) GetRunName(ctx context.Context, name string) (*RunName, string, error) {
	return c.runNames().Get(ctx, name)
}

// CreateRunName claims or reclaims a run name.
func (c *Client) CreateRunName(ctx context.Context, req CreateRunNameRequest) (*RunName, error) {
	claimed, _, err := c.runNames().Create(ctx, req)
	return claimed, err
}

// UpdateRunName reads the current ETag and retries one mismatch. Force
// sends a direct PATCH without If-Match.
func (c *Client) UpdateRunName(ctx context.Context, name string, req PatchRunNameRequest, force bool) (*RunName, error) {
	names := c.runNames()
	if force {
		updated, _, err := names.Update(ctx, name, "", req)
		return updated, err
	}
	return names.UpdateRMW(ctx, name, func(*RunName) *PatchRunNameRequest { return &req })
}

// DeleteRunName releases a claim. Releasing an already released name succeeds.
func (c *Client) DeleteRunName(ctx context.Context, name string) error {
	return c.runNames().Delete(ctx, name)
}
