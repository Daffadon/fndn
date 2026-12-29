package domain

import (
	"context"
	"os"
	"path/filepath"
	"runtime"

	"github.com/daffadon/fndn/internal/infra"
	"github.com/pelletier/go-toml"
)

func InitAirConfig(ctx context.Context, i infra.CommandRunner, path *string, initAir bool) error {
	if initAir {
		if err := i.Run(ctx, "go", []string{"run", "github.com/air-verse/air@latest", "init"}, *path); err != nil {
			return err
		}

		configPath := filepath.Join(*path, ".air.toml")

		tree, err := toml.LoadFile(configPath)
		if err != nil {
			return err
		}

		var buildCmd string
		if runtime.GOOS == "windows" {
			buildCmd = "go build -o ./tmp/main.exe ./cmd"
		} else {
			buildCmd = "go build -o ./tmp/main ./cmd"
		}

		tree.Set("build.cmd", buildCmd)

		tomlStr, err := tree.ToTomlString()
		if err != nil {
			return err
		}
		if err := os.WriteFile(configPath, []byte(tomlStr), 0644); err != nil {
			return err
		}
	}
	return nil
}
