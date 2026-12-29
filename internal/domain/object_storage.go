package domain

import (
	"errors"
	"strings"

	"github.com/daffadon/fndn/internal/pkg"
)

func InitObjectStorageConfig(path *string, os *string) error {
	if *os == None {
		return nil
	}
	if path != nil {
		folderName := "/config/storage"
		fileName := folderName + "/storage.go"
		template, err := lookup(objectStorageTemplates, "object storage", *os)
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

func InitObjectStorageConfigFile(p *Project) error {
	if p.ObjectStorage == None {
		return nil
	}
	if p.Path != nil {
		file, ok := storageConfigFiles[p.ObjectStorage]
		if !ok {
			return nil
		}
		folderName := "/config/storage"
		if err := pkg.GenericFileGenerator(p.Path, folderName, folderName+file[0], file[1]); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func GenerateSpecificStorage(storage string, path string) (string, error) {
	folderName := "/config/storage"
	fileName := resolveTarget(folderName+"/storage.go", folderName+"/storage", storage)

	t, err := lookup(objectStorageTemplates, "object storage", storage)
	if err != nil {
		return "", err
	}
	if err := pkg.GoFileGenerator(&path, folderName, fileName, t); err != nil {
		return "", err
	}
	return strings.TrimPrefix(fileName, "/"), nil
}
