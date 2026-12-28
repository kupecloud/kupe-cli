package ux

import "testing"

func TestHasColor(t *testing.T) {
	type env map[string]string
	for name, tc := range map[string]struct {
		env     env
		refuses bool // the Windows console cannot act on escape codes
		plain   bool // stdout itself has no colour
		want    bool
	}{
		"colour terminal":                {want: true},
		"no colour support":              {plain: true},
		"CI on a terminal":               {env: env{"CI": "true"}},
		"any CI value":                   {env: env{"CI": "1"}},
		"CI with forced colour":          {env: env{"CI": "true", "CLICOLOR_FORCE": "1"}, want: true},
		"NO_COLOR with any value":        {env: env{"NO_COLOR": "yes"}},
		"NO_COLOR beats forced colour":   {env: env{"NO_COLOR": "1", "CLICOLOR_FORCE": "1"}},
		"CLICOLOR=0":                     {env: env{"CLICOLOR": "0"}},
		"CLICOLOR=0 with forced colour":  {env: env{"CLICOLOR": "0", "CLICOLOR_FORCE": "1"}, want: true},
		"CLICOLOR_FORCE=0 is not forced": {env: env{"CLICOLOR_FORCE": "0"}, plain: true},
		"console refuses escape codes":   {refuses: true},
		"console refuses, ANSICON helps": {env: env{"ANSICON": "80x25"}, refuses: true, want: true},
		"console refuses, ConEmu helps":  {env: env{"ConEmuANSI": "ON"}, refuses: true, want: true},
		"console refuses, ConEmu is off": {env: env{"ConEmuANSI": "OFF"}, refuses: true},
		"console refuses, colour forced": {env: env{"CLICOLOR_FORCE": "1"}, refuses: true, want: true},
		"empty variables change nothing": {env: env{"CI": "", "NO_COLOR": ""}, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			got := hasColor(func(k string) string { return tc.env[k] }, tc.refuses, func() bool { return !tc.plain })
			if got != tc.want {
				t.Fatalf("hasColor = %v; want %v", got, tc.want)
			}
		})
	}
}
