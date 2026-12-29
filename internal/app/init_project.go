package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/infra"
	"github.com/daffadon/fndn/internal/pkg"
)

type InitProjectUseCase struct {
	Runner infra.CommandRunner
}

type initStep struct {
	progress string
	run      func() error
}

func (uc *InitProjectUseCase) Run(ctx context.Context, p *domain.Project, progressCh chan<- string) error {
	if err := pkg.ValidateModuleName(p.ModuleName); err != nil {
		return err
	}
	if err := domain.ValidateProject(p); err != nil {
		return err
	}
	if p.Name == "" {
		p.Name = pkg.ProjectName(p.ModuleName)
	}
	if p.Path == nil {
		empty := ""
		p.Path = &empty
	}
	if *p.Path == "" {
		*p.Path = p.Name
	}
	if err := os.MkdirAll(*p.Path, 0755); err != nil {
		return err
	}
	if !p.Force {
		entries, err := os.ReadDir(*p.Path)
		if err != nil {
			return err
		}
		if len(entries) > 0 {
			return fmt.Errorf("target directory %q is not empty; use --force to overwrite", *p.Path)
		}
	}

	send := func(msg string) bool {
		select {
		case progressCh <- msg:
			return true
		case <-ctx.Done():
			return false
		}
	}
	partial := func(err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w (partial scaffold may exist; rerun with --force to resume)", err)
	}

	before := snapshotFiles(*p.Path)

	// init
	// create project and init
	if !send("Running Project initialization") {
		return ctx.Err()
	}
	if pkg.IsFileExists(filepath.Join(*p.Path, "go.mod")) {
		if !send("go.mod already exists, skipping go mod init") {
			return ctx.Err()
		}
	} else if err := domain.InitProject(ctx, uc.Runner, *p.Path, p.ModuleName); err != nil {
		return partial(err)
	}

	if !send("Running git initialization") {
		return ctx.Err()
	}
	if err := domain.InitGit(ctx, uc.Runner, p.Path, p.Git); err != nil {
		return partial(err)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// run each init sequentially (single thread)
	steps := []initStep{
		// config
		{progress: "Running framework generation", run: func() error {
			return domain.InitFramework(p.Path, &p.Framework)
		}},
		{progress: "Running env config generation", run: func() error {
			return domain.InitENVConfig(p.Path)
		}},
		{progress: "Running zerolog config generation", run: func() error {
			return domain.InitZerologConfig(p.Path)
		}},
		{progress: "Running DB config generation", run: func() error {
			return domain.InitDBConfig(p.Path, &p.Database)
		}},
		{progress: "Running mq config generation", run: func() error {
			return domain.InitMQConfig(p)
		}},
		{progress: "Running in-memory store config generation", run: func() error {
			return domain.InitInMemoryConfig(p.Path, &p.InMemory)
		}},
		{progress: "Running object config generation", run: func() error {
			return domain.InitObjectStorageConfig(p.Path, &p.ObjectStorage)
		}},

		// infra
		{progress: "Running querier infra generation", run: func() error {
			return domain.InitQuerierInfra(p.Path, &p.Database)
		}},
		{progress: "Running in-memory infra generation", run: func() error {
			return domain.InitInMemoryInfra(p.Path, &p.InMemory)
		}},
		{progress: "Running mq infra generation", run: func() error {
			return domain.InitMQinfra(p)
		}},
		{progress: "Running object infra generation", run: func() error {
			return domain.InitObjectStorageInfra(p.Path, &p.ObjectStorage)
		}},

		// domain
		{progress: "Running dto example generation", run: func() error {
			return domain.InitDTODomain(p.Path)
		}},
		{progress: "Running repository example generation", run: func() error {
			return domain.InitRepositoryDomain(p.Path, p.ModuleName)
		}},
		{progress: "Running service example generation", run: func() error {
			return domain.InitServiceDomain(p.Path, p.ModuleName)
		}},
		{progress: "Running handler example generation", run: func() error {
			return domain.InitHandlerDomain(p.Path, &p.Framework, p.ModuleName)
		}},
		{progress: "Running http handler example generation", run: func() error {
			return domain.InitHTTPHandlerDomain(p.Path, &p.Framework)
		}},
		{progress: "Running pkg example generation", run: func() error {
			return domain.InitPkgExample(p.Path)
		}},

		// cmd
		{progress: "Running dependency injection file generation", run: func() error {
			return domain.InitDependencyInjection(p)
		}},
		{progress: "Running bootstraper file generation", run: func() error {
			return domain.InitBootStrap(p.Path, p.ModuleName)
		}},
		{progress: "Running server file generation", run: func() error {
			return domain.InitServer(p)
		}},
		{progress: "Running main file generation", run: func() error {
			return domain.InitMain(p.Path, p.ModuleName)
		}},

		// global config
		{progress: "Running init air config", run: func() error {
			return domain.InitAirConfig(ctx, uc.Runner, p.Path, p.Air)
		}},
		{progress: "Running config.local.yaml generation", run: func() error {
			return domain.InitYamlConfig(p)
		}},
		{progress: "Running .gitignore file generation", run: func() error {
			return domain.InitGitignoreConfig(p.Path)
		}},
		{progress: "Running Dockerfile file generation", run: func() error {
			return domain.InitDockerFileConfig(p.Path, p.Name)
		}},
		{progress: "Running docker-compose.yml file generation", run: func() error {
			return domain.InitDockerComposeConfig(p)
		}},
		{progress: "Running mq config file generation", run: func() error {
			return domain.InitMQConfigFile(p)
		}},
		{progress: "Running cache config file generation", run: func() error {
			return domain.InitInMemoryConfigFile(p)
		}},
		{progress: "Running object storage config file generation", run: func() error {
			return domain.InitObjectStorageConfigFile(p)
		}},
		{progress: "Running .env.example file generation", run: func() error {
			return domain.InitDotEnvExampleConfig(p)
		}},
		{progress: "Running readme.md file generation", run: func() error {
			return domain.InitReadme(p)
		}},
		{progress: "Running version file generation", run: func() error {
			return domain.InitVersion(p.Path)
		}},
		{progress: "Running build script file generation", run: func() error {
			return domain.InitBuildScript(p.Path, p.Name)
		}},
		{progress: "Running binary build script file generation", run: func() error {
			return domain.InitBinaryBuildScript(p.Path, p.Name)
		}},
		{progress: "Running Makefile file generation", run: func() error {
			return domain.InitMakefile(p.Path)
		}},
	}

	for i, s := range steps {
		if !send(fmt.Sprintf("[%d/%d] %s", i+1, len(steps), s.progress)) {
			return ctx.Err()
		}
		if err := s.run(); err != nil {
			return partial(err)
		}
	}
	if err := uc.finalize(ctx, *p.Path, send); err != nil {
		return partial(err)
	}
	after := snapshotFiles(*p.Path)
	created, overwritten, unchanged := diffSnapshots(before, after)
	send(fmt.Sprintf("Done: %d files created, %d overwritten, %d unchanged", created, overwritten, unchanged))
	return nil
}

// finalize runs toolchain commands needing network. Split from Run's
// file generation so scaffold stays testable offline.
func (uc *InitProjectUseCase) finalize(ctx context.Context, path string, send func(string) bool) error {
	if !send("Running go imports to resolve import") {
		return ctx.Err()
	}
	if err := uc.Runner.Run(ctx, "go", []string{"run", "golang.org/x/tools/cmd/goimports@latest", "-w", "."}, path); err != nil {
		return err
	}
	if !send("Running go get ./... to download 3rd party modules") {
		return ctx.Err()
	}
	if err := uc.Runner.Run(ctx, "go", []string{"get", "./..."}, path); err != nil {
		return err
	}
	if !send("Running go mod tidy") {
		return ctx.Err()
	}
	if err := uc.Runner.Run(ctx, "go", []string{"mod", "tidy"}, path); err != nil {
		return err
	}
	return nil
}

func snapshotFiles(root string) map[string][32]byte {
	files := map[string][32]byte{}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return nil
		}
		var sum [32]byte
		copy(sum[:], h.Sum(nil))
		files[rel] = sum
		return nil
	})
	return files
}

func diffSnapshots(before, after map[string][32]byte) (created, overwritten, unchanged int) {
	for rel, sum := range after {
		old, ok := before[rel]
		switch {
		case !ok:
			created++
		case old == sum:
			unchanged++
		default:
			overwritten++
		}
	}
	return created, overwritten, unchanged
}
