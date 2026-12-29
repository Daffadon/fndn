package app

import (
	"context"
	"fmt"

	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/infra"
	"github.com/daffadon/fndn/internal/pkg"
)

type InitGenerate struct {
	Runner infra.CommandRunner
}

type specificGenerator func(value, path string) (string, error)

func (i *InitGenerate) generators() map[domain.GeneratorType]specificGenerator {
	return map[domain.GeneratorType]specificGenerator{
		domain.GeneratorFramework: domain.GenerateSpecificFramework,
		domain.GeneratorDatabase:  domain.GenerateSpecificDatabase,
		domain.GeneratorMQ:        domain.GenerateSpecificMQ,
		domain.GeneratorCache:     domain.GenerateSpecificCache,
		domain.GeneratorStorage:   domain.GenerateSpecificStorage,
	}
}

func (i *InitGenerate) Run(ctx context.Context, g *domain.Generator, progressCh chan<- string) error {
	path := "."
	if !pkg.IsFileExists("go.mod") {
		return fmt.Errorf("no go.mod found in current directory; run this command from a Go module root")
	}
	gen, ok := i.generators()[g.Type]
	if !ok {
		return fmt.Errorf("unknown generator type %q", g.Type)
	}
	send := func(msg string) bool {
		select {
		case progressCh <- msg:
			return true
		case <-ctx.Done():
			return false
		}
	}
	if !send("Detecting existing project configuration") {
		return ctx.Err()
	}
	p, err := domain.DetectProject(path)
	if err != nil {
		return err
	}
	if !send(fmt.Sprintf("Generating %s config for %s", g.Type, g.Value)) {
		return ctx.Err()
	}
	relPath, err := gen(g.Value, path)
	if err != nil {
		return err
	}
	if !send("Wiring generated config into project") {
		return ctx.Err()
	}
	if err := wireProject(ctx, p, g); err != nil {
		return err
	}
	if !send(fmt.Sprintf("Generated %s at %s", g.Value, relPath)) {
		return ctx.Err()
	}
	if err := i.Finalize(ctx, path, progressCh); err != nil {
		return err
	}
	send(fmt.Sprintf("Done: %s config at %s and project wiring updated", g.Value, relPath))
	return nil
}

func wireProject(ctx context.Context, p *domain.Project, g *domain.Generator) error {
	regenerateAll := func() error {
		if err := domain.InitDependencyInjection(p); err != nil {
			return err
		}
		if err := domain.InitServer(p); err != nil {
			return err
		}
		if err := domain.InitYamlConfig(p); err != nil {
			return err
		}
		if err := domain.InitDockerComposeConfig(p); err != nil {
			return err
		}
		return domain.InitDotEnvExampleConfig(p)
	}
	switch g.Type {
	case domain.GeneratorFramework:
		p.Framework = g.Value
		if err := domain.InitHandlerDomain(p.Path, &p.Framework, p.ModuleName); err != nil {
			return err
		}
		if err := domain.InitHTTPHandlerDomain(p.Path, &p.Framework); err != nil {
			return err
		}
		if err := domain.InitDependencyInjection(p); err != nil {
			return err
		}
		return domain.InitServer(p)
	case domain.GeneratorDatabase:
		p.Database = g.Value
		if err := domain.InitQuerierInfra(p.Path, &p.Database); err != nil {
			return err
		}
		return regenerateAll()
	case domain.GeneratorMQ:
		p.MQ = g.Value
		if err := domain.InitMQinfra(p); err != nil {
			return err
		}
		if err := domain.InitMQConfigFile(p); err != nil {
			return err
		}
		return regenerateAll()
	case domain.GeneratorCache:
		p.InMemory = g.Value
		if err := domain.InitInMemoryInfra(p.Path, &p.InMemory); err != nil {
			return err
		}
		if err := domain.InitInMemoryConfigFile(p); err != nil {
			return err
		}
		return regenerateAll()
	case domain.GeneratorStorage:
		p.ObjectStorage = g.Value
		if err := domain.InitObjectStorageInfra(p.Path, &p.ObjectStorage); err != nil {
			return err
		}
		if err := domain.InitObjectStorageConfigFile(p); err != nil {
			return err
		}
		if err := domain.InitDependencyInjection(p); err != nil {
			return err
		}
		if err := domain.InitYamlConfig(p); err != nil {
			return err
		}
		if err := domain.InitDockerComposeConfig(p); err != nil {
			return err
		}
		return domain.InitDotEnvExampleConfig(p)
	}
	return fmt.Errorf("unknown generator type %q", g.Type)
}

// Finalize runs toolchain commands needing network. Split from Run's
// file generation so scaffold stays testable offline.
func (i *InitGenerate) Finalize(ctx context.Context, path string, progressCh chan<- string) error {
	send := func(msg string) bool {
		select {
		case progressCh <- msg:
			return true
		case <-ctx.Done():
			return false
		}
	}
	if !send("Running go get ./... to download 3rd party modules") {
		return ctx.Err()
	}
	if err := i.Runner.Run(ctx, "go", []string{"get", "./..."}, path); err != nil {
		return err
	}
	if !send("Running go mod tidy") {
		return ctx.Err()
	}
	if err := i.Runner.Run(ctx, "go", []string{"mod", "tidy"}, path); err != nil {
		return err
	}
	return nil
}
