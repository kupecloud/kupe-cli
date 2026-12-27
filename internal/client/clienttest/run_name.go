package clienttest

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/kupecloud/kupe-cli/internal/client"
)

func (f *Fake) CheckRunName(_ context.Context, name string) (*client.RunNameAvailability, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("CheckRunName:" + name)
	result := &client.RunNameAvailability{Name: name, Available: true}
	if claim, ok := f.RunNames[name]; ok {
		if claim.Phase == "Released" {
			result.Reason = "cooling_down"
		} else {
			result.Available, result.Reason = false, "taken"
		}
	}
	return result, nil
}

func (f *Fake) ListRunNames(_ context.Context) ([]client.RunName, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("ListRunNames")
	items := make([]client.RunName, 0, len(f.RunNames))
	for _, claim := range f.RunNames {
		items = append(items, cloneRunName(claim))
	}
	slices.SortFunc(items, func(a, b client.RunName) int { return strings.Compare(a.Name, b.Name) })
	return items, nil
}

func (f *Fake) GetRunName(_ context.Context, name string) (*client.RunName, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("GetRunName:" + name)
	claim, ok := f.RunNames[name]
	if !ok {
		return nil, "", &client.APIError{StatusCode: http.StatusNotFound}
	}
	item := cloneRunName(claim)
	return &item, `"fake-etag"`, nil
}

func (f *Fake) CreateRunName(_ context.Context, req client.CreateRunNameRequest) (*client.RunName, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("CreateRunName:" + req.Name)
	claim, ok := f.RunNames[req.Name]
	if !ok {
		claim = client.RunName{
			Name:      req.Name,
			Hostname:  req.Name + ".kupe.run",
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
			UsedBy:    []client.RunNameUse{},
		}
	} else if claim.Phase != "Released" {
		if claim.Cluster != req.Cluster {
			return nil, &client.APIError{StatusCode: http.StatusConflict}
		}
		item := cloneRunName(claim)
		return &item, nil
	}
	claim.Cluster, claim.Phase, claim.ReleasedAt = req.Cluster, "Pending", ""
	f.RunNames[req.Name] = claim
	item := cloneRunName(claim)
	return &item, nil
}

func (f *Fake) UpdateRunName(_ context.Context, name string, req client.PatchRunNameRequest, _ bool) (*client.RunName, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("UpdateRunName:" + name)
	claim, ok := f.RunNames[name]
	if !ok {
		return nil, &client.APIError{StatusCode: http.StatusNotFound}
	}
	if claim.Phase == "Released" {
		return nil, &client.APIError{StatusCode: http.StatusConflict, Code: "run_name_released"}
	}
	claim.Cluster = req.Cluster
	f.RunNames[name] = claim
	item := cloneRunName(claim)
	return &item, nil
}

func (f *Fake) DeleteRunName(_ context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.record("DeleteRunName:" + name)
	claim, ok := f.RunNames[name]
	if !ok {
		return &client.APIError{StatusCode: http.StatusNotFound}
	}
	if claim.Phase != "Released" {
		claim.Phase = "Released"
		claim.ReleasedAt = time.Now().UTC().Format(time.RFC3339)
		f.RunNames[name] = claim
	}
	return nil
}

func cloneRunName(claim client.RunName) client.RunName {
	claim.UsedBy = slices.Clone(claim.UsedBy)
	return claim
}
