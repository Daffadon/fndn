package cmd

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/pkg"
	"github.com/daffadon/fndn/internal/ui/cli/main_init"
	"github.com/spf13/cobra"
)

var initFlags struct {
	module       string
	framework    string
	database     string
	mq           string
	cache        string
	storage      string
	defaultStack bool
	force        bool
	git          bool
	air          bool
}

var initCmd = &cobra.Command{
	Use:   "init [path]",
	Short: "Initialize a new Go project",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var targetPath string
		if len(args) == 1 {
			abs, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			targetPath = abs
		}
		if initFlags.module == "" {
			for _, name := range []string{"framework", "database", "mq", "cache", "storage", "default", "git", "air"} {
				if cmd.Flags().Changed(name) {
					return fmt.Errorf("non-interactive init requires --module")
				}
			}
			return main_init.RunModuleInput(targetPath, initFlags.force)
		}
		if initFlags.defaultStack {
			for _, name := range []string{"framework", "database", "mq", "cache", "storage"} {
				if cmd.Flags().Changed(name) {
					return fmt.Errorf("--default cannot be combined with --%s", name)
				}
			}
		}
		module := strings.TrimSpace(initFlags.module)
		p := &domain.Project{
			ModuleName:    module,
			Name:          pkg.ProjectName(module),
			Path:          &targetPath,
			Git:           initFlags.git,
			Air:           initFlags.air,
			Force:         initFlags.force,
			Framework:     "gin",
			Database:      "postgresql",
			MQ:            "nats",
			InMemory:      "redis",
			ObjectStorage: "rustfs",
		}
		if !initFlags.defaultStack {
			p.Framework = normalizeTech(initFlags.framework)
			p.Database = normalizeTech(initFlags.database)
			p.MQ = normalizeTech(initFlags.mq)
			p.InMemory = normalizeTech(initFlags.cache)
			p.ObjectStorage = normalizeTech(initFlags.storage)
		}
		return main_init.RunHeadless(context.Background(), p)
	},
}

func normalizeTech(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "postgres":
		return "postgresql"
	case "mongo":
		return "mongodb"
	case "gorilla":
		return "gorilla/mux"
	case "sqs":
		return "amazon sqs"
	}
	return v
}

func init() {
	initCmd.Flags().StringVar(&initFlags.module, "module", "", "Go module path (enables non-interactive mode)")
	initCmd.Flags().StringVar(&initFlags.framework, "framework", "gin", "framework: gin|chi|echo|fiber|gorilla/mux")
	initCmd.Flags().StringVar(&initFlags.database, "database", "postgresql", "database: postgresql|mariadb|clickhouse|mongodb|ferretdb|neo4j|none")
	initCmd.Flags().StringVar(&initFlags.mq, "mq", "nats", "message queue: nats|rabbitmq|kafka|amazon sqs|none")
	initCmd.Flags().StringVar(&initFlags.cache, "cache", "redis", "cache: redis|valkey|dragonfly|redict|none")
	initCmd.Flags().StringVar(&initFlags.storage, "storage", "rustfs", "object storage: rustfs|seaweedfs|minio|none")
	initCmd.Flags().BoolVar(&initFlags.defaultStack, "default", false, "use the default tech stack (non-interactive)")
	initCmd.Flags().BoolVar(&initFlags.force, "force", false, "overwrite files in a non-empty target directory")
	initCmd.Flags().BoolVar(&initFlags.git, "git", true, "initialize git repository")
	initCmd.Flags().BoolVar(&initFlags.air, "air", true, "initialize air hot reload config")
}
