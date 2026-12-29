package cli_framework

import (
	"context"

	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

var options = []string{"Gin", "Chi", "Echo", "Fiber", "Gorilla/mux"}

func RunGenerateFrameworkConfig() error {
	return main_generate.Run(domain.GeneratorFramework, "Framework", options)
}

func RunGenerateFrameworkConfigWithValue(value string) error {
	return main_generate.RunHeadless(context.Background(), domain.GeneratorFramework, "Framework", options, value)
}
