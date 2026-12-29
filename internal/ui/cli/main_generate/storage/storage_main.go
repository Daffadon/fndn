package cli_storage

import (
	"context"

	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

var options = []string{"RustFS", "SeaweedFS", "MinIO"}

func RunGenerateStorageConfig() error {
	return main_generate.Run(domain.GeneratorStorage, "Object Storage", options)
}

func RunGenerateStorageConfigWithValue(value string) error {
	return main_generate.RunHeadless(context.Background(), domain.GeneratorStorage, "Object Storage", options, value)
}
