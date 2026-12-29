package pkg

import "testing"

func TestValidateModuleName(t *testing.T) {
	valid := []string{"github.com/example/demo", "demo", "example.com/foo-bar_v2/baz", "github.com/example/demo/v2"}
	for _, m := range valid {
		if err := ValidateModuleName(m); err != nil {
			t.Errorf("ValidateModuleName(%q) = %v, want nil", m, err)
		}
	}
	invalid := []string{"", "   ", "github.com/foo/../bar", `github.com\foo\bar`, "github.com/foo bar", "github.com//foo", "github.com/foo/"}
	for _, m := range invalid {
		if err := ValidateModuleName(m); err == nil {
			t.Errorf("ValidateModuleName(%q) = nil, want error", m)
		}
	}
}

func TestProjectName(t *testing.T) {
	cases := map[string]string{
		"github.com/example/demo":    "demo",
		"github.com/example/demo/v2": "demo",
		"demo":                       "demo",
	}
	for in, want := range cases {
		if got := ProjectName(in); got != want {
			t.Errorf("ProjectName(%q) = %q, want %q", in, got, want)
		}
	}
}
