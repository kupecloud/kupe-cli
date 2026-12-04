package client

import (
	"context"
	"errors"
	"net/http"
)

// Secret mirrors the API's secret definition response. The server stores the
// actual secret material in Vault and only
// returns metadata: the Vault path pointer plus a list of clusters/
// namespaces the secret is synced to.
type Secret struct {
	Tags            map[string]string `json:"tags" yaml:"tags"`
	PlatformTags    map[string]string `json:"platformTags,omitempty" yaml:"platformTags,omitempty"`
	Name            string            `json:"name" yaml:"name"`
	Generation      int64             `json:"generation" yaml:"generation"`
	SecretPath      string            `json:"secretPath" yaml:"secretPath"`
	Sync            []SyncTarget      `json:"sync,omitempty" yaml:"sync,omitempty"`
	Status          *SecretStatus     `json:"status,omitempty" yaml:"status,omitempty"`
	ResourceVersion string            `json:"resourceVersion" yaml:"resourceVersion"`
	CreatedAt       string            `json:"createdAt" yaml:"createdAt"`
}

// SyncTarget pins a managed secret into a specific cluster + namespace.
// SecretName is optional; if empty, the server defaults to Secret.Name.
type SyncTarget struct {
	Cluster    string   `json:"cluster" yaml:"cluster"`
	Namespace  string   `json:"namespace" yaml:"namespace"`
	SecretName string   `json:"secretName,omitempty" yaml:"secretName,omitempty"`
	Keys       []string `json:"keys,omitempty" yaml:"keys,omitempty"`
}

// SecretStatus carries the operator's observed state. Phase values
// (Pending / Active / Degraded / Deleting) mirror the CRD.
type SecretStatus struct {
	Phase              string               `json:"phase" yaml:"phase"`
	ObservedGeneration int64                `json:"observedGeneration,omitempty" yaml:"observedGeneration,omitempty"`
	ObservedRefresh    string               `json:"observedRefresh,omitempty" yaml:"observedRefresh,omitempty"`
	Refresh            *SecretRefreshStatus `json:"refresh,omitempty" yaml:"refresh,omitempty"`
	Conditions         []Condition          `json:"conditions,omitempty" yaml:"conditions,omitempty"`
	SyncStatuses       []SecretTargetStatus `json:"syncStatuses,omitempty" yaml:"syncStatuses,omitempty"`
}

// SecretRefreshStatus records the requested refresh and its observed delivery.
type SecretRefreshStatus struct {
	RequestedAt string `json:"requestedAt,omitempty" yaml:"requestedAt,omitempty"`
	ObservedAt  string `json:"observedAt,omitempty" yaml:"observedAt,omitempty"`
	Pending     bool   `json:"pending" yaml:"pending"`
}

// SecretTargetStatus describes delivery into one cluster namespace.
type SecretTargetStatus struct {
	Cluster          string `json:"cluster" yaml:"cluster"`
	Namespace        string `json:"namespace" yaml:"namespace"`
	SecretName       string `json:"secretName,omitempty" yaml:"secretName,omitempty"`
	Phase            string `json:"phase" yaml:"phase"`
	Reason           string `json:"reason,omitempty" yaml:"reason,omitempty"`
	DeliveredRefresh string `json:"deliveredRefresh,omitempty" yaml:"deliveredRefresh,omitempty"`
	LastDeliveredAt  string `json:"lastDeliveredAt,omitempty" yaml:"lastDeliveredAt,omitempty"`
	Message          string `json:"message,omitempty" yaml:"message,omitempty"`
}

// CreateSecretRequest is the POST body.
type CreateSecretRequest struct {
	Tags       map[string]string `json:"tags,omitempty"`
	Name       string            `json:"name"`
	SecretPath string            `json:"secretPath"`
	Sync       []SyncTarget      `json:"sync,omitempty"`
}

// PatchSecretRequest updates a secret. Tags and the sync list are mutable via
// the API — secretPath is immutable post-create (the CRD is too, because
// the secret is seeded once into Vault).
type PatchSecretRequest struct {
	Tags *map[string]string `json:"tags,omitempty"`
	Sync *[]SyncTarget      `json:"sync,omitempty"`
}

// SecretMutator is the UpdateSecretRMW callback. Return nil to no-op.
type SecretMutator func(current *Secret) *PatchSecretRequest

// ErrSecretRMWContention mirrors ErrRMWContention for secret updates.
var ErrSecretRMWContention = errors.New("secret: concurrent update contention; retry")

// ListSecrets returns every secret in the tenant.
func (c *Client) ListSecrets(ctx context.Context, tags ...string) ([]Secret, error) {
	return newResource[Secret, CreateSecretRequest, PatchSecretRequest](c, "secrets").List(ctx, tags...)
}

// GetSecret returns a single secret + its ETag.
func (c *Client) GetSecret(ctx context.Context, name string) (*Secret, string, error) {
	var secret Secret
	etag, err := c.request(ctx, http.MethodGet, c.tenantPath("secrets", name), nil, &secret)
	if err != nil {
		return nil, "", err
	}
	return &secret, etag, nil
}

// CreateSecret posts a new secret.
func (c *Client) CreateSecret(ctx context.Context, req CreateSecretRequest) (*Secret, string, error) {
	var secret Secret
	etag, err := c.request(ctx, http.MethodPost, c.tenantPath("secrets"), req, &secret)
	if err != nil {
		return nil, "", err
	}
	return &secret, etag, nil
}

// UpdateSecret patches a secret with optimistic locking.
func (c *Client) UpdateSecret(ctx context.Context, name, etag string, req PatchSecretRequest) (*Secret, string, error) {
	var secret Secret
	newETag, err := c.requestWithETag(ctx, http.MethodPatch, c.tenantPath("secrets", name), etag, req, &secret)
	if err != nil {
		return nil, "", err
	}
	return &secret, newETag, nil
}

// UpdateSecretRMW is the read-modify-write helper for `secret update`.
// Mirrors UpdateClusterRMW — one 412 retry, then ErrSecretRMWContention.
func (c *Client) UpdateSecretRMW(ctx context.Context, name string, mutate SecretMutator) (*Secret, error) {
	return updateRMW(ctx,
		func(ctx context.Context) (*Secret, string, error) { return c.GetSecret(ctx, name) },
		func(ctx context.Context, etag string, req PatchSecretRequest) (*Secret, string, error) {
			return c.UpdateSecret(ctx, name, etag, req)
		},
		mutate, ErrSecretRMWContention)
}

// DeleteSecret revokes a secret.
func (c *Client) DeleteSecret(ctx context.Context, name string) error {
	_, err := c.request(ctx, http.MethodDelete, c.tenantPath("secrets", name), nil, nil)
	return err
}

// RefreshSecret asks the platform to read and deliver the current stored values.
func (c *Client) RefreshSecret(ctx context.Context, name string) (string, error) {
	var response struct {
		RequestedAt string `json:"requestedAt"`
	}
	_, err := c.request(ctx, http.MethodPost, c.tenantPath("secrets", name, "refresh"), nil, &response)
	return response.RequestedAt, err
}
