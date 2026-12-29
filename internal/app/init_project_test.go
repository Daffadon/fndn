package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daffadon/fndn/internal/domain"
)

type fakeRunner struct {
	calls []string
}

func (f *fakeRunner) Run(ctx context.Context, name string, args []string, dir string) error {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	return nil
}

func TestInitProjectDefaultScaffold(t *testing.T) {
	dir := t.TempDir()
	runner := &fakeRunner{}
	uc := &InitProjectUseCase{Runner: runner}

	p := &domain.Project{
		ModuleName:    "github.com/example/demo",
		Name:          "demo",
		Path:          &dir,
		Framework:     "gin",
		Database:      "postgresql",
		MQ:            "nats",
		InMemory:      "redis",
		ObjectStorage: "rustfs",
		Git:           true,
		Air:           false,
	}

	progress := make(chan string, 128)
	err := uc.Run(context.Background(), p, progress)
	close(progress)
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	expected := []string{
		"cmd/main.go",
		"cmd/bootstrap/bootstrap.go",
		"cmd/di/container.go",
		"cmd/server/server.go",
		"config/router/http.go",
		"config/env/env.go",
		"config/logger/zerolog.go",
		"config/storage/db.go",
		"config/storage/storage.go",
		"config/mq/mq.go",
		"config/mq/nats-server.conf",
		"config/cache/cache.go",
		"internal/domain/dto/todo.go",
		"internal/domain/repository/todo.go",
		"internal/domain/service/todo.go",
		"internal/domain/handler/todo.go",
		"internal/domain/handler/http.go",
		"internal/infra/storage/querier.go",
		"internal/infra/cache/redis_infra.go",
		"internal/infra/mq/jetstream_infra.go",
		"internal/infra/storage/rustfs.go",
		"config.local.yaml",
		"docker-compose.yml",
		"Dockerfile",
		".env.example",
		".gitignore",
		"README.md",
		"VERSION",
		"Makefile",
	}
	for _, rel := range expected {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Errorf("missing generated file %s: %v", rel, err)
		}
	}

	if len(runner.calls) == 0 {
		t.Fatal("expected toolchain commands to run")
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/example/demo\n\ngo 1.26.8\n"), 0644); err != nil {
		t.Fatal(err)
	}
	detected, err := domain.DetectProject(dir)
	if err != nil {
		t.Fatalf("DetectProject failed: %v", err)
	}
	if detected.Framework != "gin" || detected.Database != "postgresql" || detected.MQ != "nats" || detected.InMemory != "redis" || detected.ObjectStorage != "rustfs" {
		t.Fatalf("DetectProject got %+v", detected)
	}
}

func TestInitGenerateRewiresProject(t *testing.T) {
	dir := t.TempDir()
	p := &domain.Project{
		ModuleName: "github.com/example/demo", Name: "demo", Path: &dir,
		Framework: "gin", Database: "postgresql", MQ: "nats", InMemory: "redis", ObjectStorage: "rustfs",
	}
	uc := &InitProjectUseCase{Runner: &fakeRunner{}}
	ch := make(chan string, 128)
	if err := uc.Run(context.Background(), p, ch); err != nil {
		t.Fatalf("init failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/example/demo\n\ngo 1.26.8\n"), 0644); err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	ig := &InitGenerate{Runner: &fakeRunner{}}
	progress := make(chan string, 128)
	if err := ig.Run(context.Background(), &domain.Generator{Type: domain.GeneratorDatabase, Value: "mariadb"}, progress); err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	container, _ := os.ReadFile(filepath.Join(dir, "cmd/di/container.go"))
	if !strings.Contains(string(container), "NewMariaDBConn") {
		t.Fatalf("container not rewired to mariadb:\n%s", container)
	}
	yamlCfg, _ := os.ReadFile(filepath.Join(dir, "config.local.yaml"))
	if !strings.Contains(string(yamlCfg), "port: \"3306\"") {
		t.Fatalf("config.local.yaml not updated:\n%s", yamlCfg)
	}
	compose, _ := os.ReadFile(filepath.Join(dir, "docker-compose.yml"))
	if !strings.Contains(string(compose), "mariadb:13.1.2-ubi10") {
		t.Fatalf("docker-compose.yml not updated:\n%s", compose)
	}
}
