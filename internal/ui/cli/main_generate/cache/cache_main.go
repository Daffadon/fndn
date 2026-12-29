package cli_cache

import (
	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

func RunGenerateCacheConfig() error {
	return main_generate.Run(domain.GeneratorCache, "In-memory Store/Cache", []string{"Redis", "Valkey", "Dragonfly", "Redict"})
}
