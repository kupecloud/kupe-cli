package printer

import (
	"strings"

	"github.com/kupecloud/kupe-cli/internal/client"
)

// RunNameColumns renders the list view.
func RunNameColumns() Columns {
	columns := RunNameDetailColumns()
	for i := range columns {
		columns[i].Name = strings.ToUpper(columns[i].Name)
	}
	return columns
}

// RunNameDetailColumns renders the single-name view.
func RunNameDetailColumns() Columns {
	return Columns{
		{Name: "Name", Get: func(v any) string { return runName(v).Name }},
		{Name: "Hostname", Get: func(v any) string { return runName(v).Hostname }},
		{Name: "Cluster", Get: func(v any) string { return runName(v).Cluster }},
		{Name: "State", Get: func(v any) string { return runName(v).Phase }},
		{Name: "Used By", Get: runNameUses},
		{Name: "Age", Get: func(v any) string { return ageFromRFC3339(runName(v).CreatedAt) }},
	}
}

func runName(v any) *client.RunName { return rowOf[client.RunName](v) }

func runNameUses(v any) string {
	uses := runName(v).UsedBy
	if len(uses) == 0 {
		return "(none)"
	}
	refs := make([]string, 0, len(uses))
	for _, use := range uses {
		refs = append(refs, RunNameUseText(use))
	}
	return strings.Join(refs, ", ")
}

// RunNameUseText formats a reference for tables and refusal messages.
func RunNameUseText(use client.RunNameUse) string {
	name := use.Name
	if use.Namespace != "" {
		name = use.Namespace + "/" + name
	}
	return use.Kind + " " + name
}
