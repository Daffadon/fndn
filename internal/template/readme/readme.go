package readme

import _ "embed"

//go:embed readme.md
var template string

func CopyReadmeTemplate() (string, error) {
	return template, nil
}
