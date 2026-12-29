package pkg

import (
	"fmt"
	"strconv"
	"strings"
)

func LastSegment(module string) string {
	parts := strings.Split(module, "/")
	return parts[len(parts)-1]
}

// ProjectName derives a project name from a module path, ignoring a trailing
// major version segment such as /v2.
func ProjectName(module string) string {
	parts := strings.Split(module, "/")
	if len(parts) > 1 {
		last := parts[len(parts)-1]
		if len(last) > 1 && last[0] == 'v' {
			if _, err := strconv.Atoi(last[1:]); err == nil {
				return parts[len(parts)-2]
			}
		}
	}
	return parts[len(parts)-1]
}

// ValidateModuleName checks that module looks like a Go module path safe to
// use in imports, directories and generated scripts.
func ValidateModuleName(module string) error {
	module = strings.TrimSpace(module)
	if module == "" {
		return fmt.Errorf("module name cannot be empty")
	}
	if strings.Contains(module, "\\") {
		return fmt.Errorf("module name %q must use forward slashes", module)
	}
	for _, segment := range strings.Split(module, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("module name %q has an invalid path segment", module)
		}
		for _, r := range segment {
			valid := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
				(r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-'
			if !valid {
				return fmt.Errorf("module name %q contains invalid character %q", module, r)
			}
		}
	}
	if name := ProjectName(module); name == "" || name == "." || name == ".." {
		return fmt.Errorf("module name %q does not yield a valid project name", module)
	}
	return nil
}
