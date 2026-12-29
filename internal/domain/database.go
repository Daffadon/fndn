package domain

import (
	"errors"
	"strings"

	"github.com/daffadon/fndn/internal/pkg"
)

func InitDBConfig(path *string, db *string) error {
	if *db == None {
		return nil
	}
	if path != nil {
		folderName := "/config/storage"
		fileName := folderName + "/db.go"

		template, err := lookup(databaseTemplates, "database", *db)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(path, folderName, fileName, template); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func GenerateSpecificDatabase(db string, path string) (string, error) {
	folderName := "/config/storage"
	fileName := resolveTarget(folderName+"/db.go", folderName+"/db", db)

	template, err := lookup(databaseTemplates, "database", db)
	if err != nil {
		return "", err
	}
	if err := pkg.GoFileGenerator(&path, folderName, fileName, template); err != nil {
		return "", err
	}
	return strings.TrimPrefix(fileName, "/"), nil
}
