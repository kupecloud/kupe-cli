package printer

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// FormatTags renders user tags first and marks read-only platform tags.
func FormatTags(user, platform map[string]string) string {
	pairs := make([]string, 0, len(user)+len(platform))
	appendTags := func(tags map[string]string, suffix string) {
		keys := make([]string, 0, len(tags))
		for key := range tags {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			pairs = append(pairs, quoteControl(key)+"="+quoteControl(tags[key])+suffix)
		}
	}
	appendTags(user, "")
	appendTags(platform, " (platform)")
	if len(pairs) == 0 {
		return "(none)"
	}
	return strings.Join(pairs, ", ")
}

func quoteControl(s string) string {
	if strings.ContainsFunc(s, unicode.IsControl) {
		return fmt.Sprintf("%q", s)
	}
	return s
}

func tagsColumn(wide bool, get func(any) (user, platform map[string]string)) Column {
	name := "Tags"
	if wide {
		name = "TAGS"
	}
	return Column{Name: name, Wide: wide, Get: func(v any) string {
		return FormatTags(get(v))
	}}
}
