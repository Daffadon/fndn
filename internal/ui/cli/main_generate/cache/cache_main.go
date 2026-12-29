package cli_cache

import (
	"context"

	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

var options = domain.CacheOptions()

func RunGenerateCacheConfig() error {
	return main_generate.Run(domain.GeneratorCache, "In-memory Store/Cache", options)
}

func RunGenerateCacheConfigWithValue(value string) error {
	return main_generate.RunHeadless(context.Background(), domain.GeneratorCache, "In-memory Store/Cache", options, value)
}
