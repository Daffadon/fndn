package cli_database

import (
	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

func RunGenerateDatabaseConfig() error {
	return main_generate.Run(domain.GeneratorDatabase, "Database", []string{"Postgresql", "MariaDB", "ClickHouse", "MongoDB", "FerretDB", "Neo4j"})
}
