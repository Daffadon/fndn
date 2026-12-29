package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/daffadon/fndn/internal/domain"
)

type fakeRunner struct {
	calls []string
}

func (f *fakeRunner) Run(name string, args []string, dir string) error {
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
	err := uc.Run(p, progress)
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
}
