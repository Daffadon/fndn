package domain

import (
	"errors"

	"github.com/daffadon/fndn/internal/pkg"
)

func InitQuerierInfra(path *string, database *string) error {
	if *database == None {
		return nil
	}
	if path != nil {
		folderName := "/internal/infra/storage"
		fileName := folderName + "/querier.go"
		s, err := lookup(querierTemplates, "database", *database)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(path, folderName, fileName, s); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func InitInMemoryInfra(path *string, inMemory *string) error {
	if *inMemory == None {
		return nil
	}
	if path != nil {
		folderName := "/internal/infra/cache"
		file, err := lookupFile(inMemoryInfraFiles, "in-memory store", *inMemory)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(path, folderName, folderName+file[0], file[1]); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func InitMQinfra(p *Project) error {
	if p.MQ == None {
		return nil
	}
	if p.Path != nil {
		folderName := "/internal/infra/mq"
		file, err := lookupFile(mqInfraFiles, "message queue", p.MQ)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(p.Path, folderName, folderName+file[0], file[1]); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}

func InitObjectStorageInfra(path, os *string) error {
	if *os == None {
		return nil
	}
	if path != nil {
		folderName := "/internal/infra/storage"
		file, err := lookupFile(objectStorageInfraFiles, "object storage", *os)
		if err != nil {
			return err
		}
		if err := pkg.GoFileGenerator(path, folderName, folderName+file[0], file[1]); err != nil {
			return err
		}
		return nil
	}
	return errors.New("path is nil")
}
