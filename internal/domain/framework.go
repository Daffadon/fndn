package domain

import (
	"errors"
	"strings"

	"github.com/daffadon/fndn/internal/pkg"
)

func InitFramework(path *string, framework *string) error {
	if path != nil {
		folderName := "/config/router"
		fileName := folderName + "/http.go"
		t, err := lookup(frameworkTemplates, "framework", *framework)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(path, folderName, fileName, t); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func GenerateSpecificFramework(framework string, path string) (string, error) {
	folderName := "/config/router"
	fileName := resolveTarget(folderName+"/http.go", folderName+"/http", framework)

	t, err := lookup(frameworkTemplates, "framework", framework)
	if err != nil {
		return "", err
	}
	if err := pkg.GoFileGenerator(&path, folderName, fileName, t); err != nil {
		return "", err
	}
	return strings.TrimPrefix(fileName, "/"), nil
}
