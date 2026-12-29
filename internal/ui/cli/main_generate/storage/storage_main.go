package cli_storage

import (
	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

func RunGenerateStorageConfig() error {
	return main_generate.Run(domain.GeneratorStorage, "Object Storage", []string{"RustFS", "SeaweedFS", "MinIO"})
}
