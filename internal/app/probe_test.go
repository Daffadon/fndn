package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/daffadon/fndn/internal/domain"
)

func TestInitProjectAllStacks(t *testing.T) {
	combos := []domain.Project{
		{Framework: "gin", Database: "postgresql", MQ: "nats", InMemory: "redis", ObjectStorage: "rustfs"},
		{Framework: "fiber", Database: "clickhouse", MQ: "rabbitmq", InMemory: "valkey", ObjectStorage: "seaweedfs"},
		{Framework: "echo", Database: "mongodb", MQ: "kafka", InMemory: "dragonfly", ObjectStorage: "minio"},
		{Framework: "chi", Database: "mariadb", MQ: "amazon sqs", InMemory: "redict", ObjectStorage: "none"},
		{Framework: "gorilla/mux", Database: "ferretdb", MQ: "none", InMemory: "none", ObjectStorage: "none"},
		{Framework: "gin", Database: "neo4j", MQ: "none", InMemory: "none", ObjectStorage: "none"},
		{Framework: "gin", Database: "none", MQ: "none", InMemory: "none", ObjectStorage: "none"},
	}
	for i, c := range combos {
		dir := filepath.Join(t.TempDir(), "sample")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		p := c
		p.ModuleName = "github.com/example/demo"
		p.Name = "demo"
		p.Path = &dir
		p.Force = true
		uc := &InitProjectUseCase{Runner: &fakeRunner{}}
		ch := make(chan string, 128)
		if err := uc.Run(context.Background(), &p, ch); err != nil {
			t.Errorf("combo %d failed: %v", i, err)
		}
		for _, rel := range []string{"cmd/server/server.go", "cmd/di/container.go", "config.local.yaml", "docker-compose.yml"} {
			if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
				t.Errorf("combo %d missing %s: %v", i, rel, err)
			}
		}
	}
}
