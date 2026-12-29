package readme

import _ "embed"

//go:embed readme.md
var template string

func Template() string {
	return template
}
