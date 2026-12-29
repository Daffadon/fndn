package domain

import (
	"context"
	"errors"

	"github.com/daffadon/fndn/internal/infra"
)

type Project struct {
	ModuleName    string
	Name          string
	Path          *string
	Framework     string
	Database      string
	MQ            string
	InMemory      string
	ObjectStorage string
	Git           bool
	Air           bool
	Force         bool
}

func InitProject(ctx context.Context, i infra.CommandRunner, path, moduleName string) error {
	return i.Run(ctx, "go", []string{"mod", "init", moduleName}, path)
}

func InitGit(ctx context.Context, i infra.CommandRunner, path *string, isInit bool) error {
	if isInit {
		if path == nil {
			return errors.New("path is nil")
		}
		return i.Run(ctx, "git", []string{"init"}, *path)
	}
	return nil
}

// ValidateProject checks that every selected tech stack value is supported.
func ValidateProject(p *Project) error {
	if _, err := lookup(frameworkTemplates, "framework", p.Framework); err != nil {
		return err
	}
	if p.Database != None {
		if _, err := lookup(databaseTemplates, "database", p.Database); err != nil {
			return err
		}
	}
	if p.MQ != None {
		if _, err := lookup(mqTemplates, "message queue", p.MQ); err != nil {
			return err
		}
	}
	if p.InMemory != None {
		if _, err := lookup(cacheTemplates, "in-memory store", p.InMemory); err != nil {
			return err
		}
	}
	if p.ObjectStorage != None {
		if _, err := lookup(objectStorageTemplates, "object storage", p.ObjectStorage); err != nil {
			return err
		}
	}
	return nil
}
