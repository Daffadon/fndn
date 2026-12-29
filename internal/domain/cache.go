package domain

import (
	"errors"
	"strings"

	"github.com/daffadon/fndn/internal/pkg"
)

func InitInMemoryConfig(path *string, inMemory *string) error {
	if *inMemory == None {
		return nil
	}
	if path != nil {
		folderName := "/config/cache"
		fileName := folderName + "/cache.go"

		template, err := lookup(cacheTemplates, "cache", *inMemory)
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

func InitInMemoryConfigFile(p *Project) error {
	if p.InMemory == None {
		return nil
	}
	if p.Path != nil {
		file, ok := cacheConfigFiles[p.InMemory]
		if !ok {
			return nil
		}
		folderName := "/config/cache"
		if err := pkg.GenericFileGenerator(p.Path, folderName, folderName+file[0], file[1]); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func GenerateSpecificCache(cache string, path string) (string, error) {
	folderName := "/config/cache"
	fileName := resolveTarget(folderName+"/cache.go", folderName+"/cache", cache)

	t, err := lookup(cacheTemplates, "cache", cache)
	if err != nil {
		return "", err
	}
	if err := pkg.GoFileGenerator(&path, folderName, fileName, t); err != nil {
		return "", err
	}
	return strings.TrimPrefix(fileName, "/"), nil
}
