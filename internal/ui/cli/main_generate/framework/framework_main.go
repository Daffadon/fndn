package cli_framework

import (
	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

func RunGenerateFrameworkConfig() error {
	return main_generate.Run(domain.GeneratorFramework, "Framework", []string{"Gin", "Chi", "Echo", "Fiber", "Gorilla/mux"})
}
