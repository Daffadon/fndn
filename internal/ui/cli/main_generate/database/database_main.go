package cli_database

import (
	"context"

	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

var options = []string{"Postgresql", "MariaDB", "ClickHouse", "MongoDB", "FerretDB", "Neo4j"}

func RunGenerateDatabaseConfig() error {
	return main_generate.Run(domain.GeneratorDatabase, "Database", options)
}

func RunGenerateDatabaseConfigWithValue(value string) error {
	return main_generate.RunHeadless(context.Background(), domain.GeneratorDatabase, "Database", options, value)
}
