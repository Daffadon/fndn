package domain

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/daffadon/fndn/internal/pkg"
)

var (
	diFrameworkRe = regexp.MustCompile(`router\.(NewHTTP\w+)\)`)
	diDBRe        = regexp.MustCompile(`storage\.(New\w+Conn)\)`)
	diMQRe        = regexp.MustCompile(`\bmq\.(New\w+Connection)\)`)
	diCacheRe     = regexp.MustCompile(`cache\.(New\w+Connection)\)`)
	diOSRe        = regexp.MustCompile(`storage\.(New\w+Connection)\)`)
)

// DetectProject reads a generated project's go.mod and cmd/di/container.go to
// recover its current stack so generate can rewire it.
func DetectProject(path string) (*Project, error) {
	goMod, err := os.ReadFile(filepath.Join(path, "go.mod"))
	if err != nil {
		return nil, err
	}
	module := ""
	for _, line := range strings.Split(string(goMod), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			module = fields[1]
			break
		}
	}
	if module == "" {
		return nil, fmt.Errorf("could not read module name from go.mod")
	}
	container, err := os.ReadFile(filepath.Join(path, "cmd", "di", "container.go"))
	if err != nil {
		return nil, fmt.Errorf("missing cmd/di/container.go: generate expects a project created by fndn init")
	}
	content := string(container)
	p := &Project{
		ModuleName: module,
		Name:       pkg.ProjectName(module),
		Path:       &path,
		Framework: detectValue(content, diFrameworkRe, map[string]string{
			"NewHTTPGin": "gin", "NewHTTPChi": "chi", "NewHTTPEcho": "echo",
			"NewHTTPFiber": "fiber", "NewHTTPMux": "gorilla/mux",
		}),
		Database: detectValue(content, diDBRe, map[string]string{
			"NewPostgresqlConn": "postgresql", "NewMariaDBConn": "mariadb",
			"NewClickhouseConn": "clickhouse", "NewMongoDBConn": "mongodb",
			"NewFerretDBConn": "ferretdb", "NewNeoFourJConn": "neo4j",
		}),
		MQ: detectValue(content, diMQRe, map[string]string{
			"NewNatsConnection": "nats", "NewRabbitMQConnection": "rabbitmq",
			"NewKafkaConnection": "kafka", "NewSQSConnection": "amazon sqs",
		}),
		InMemory: detectValue(content, diCacheRe, map[string]string{
			"NewRedisConnection": "redis", "NewValkeyConnection": "valkey",
			"NewDragonflyConnection": "dragonfly", "NewRedictConnection": "redict",
		}),
		ObjectStorage: detectValue(content, diOSRe, map[string]string{
			"NewRustfsConnection": "rustfs", "NewSeaweedfsConnection": "seaweedfs",
			"NewMinioConnection": "minio",
		}),
	}
	return p, nil
}

func detectValue(content string, re *regexp.Regexp, names map[string]string) string {
	m := re.FindStringSubmatch(content)
	if len(m) < 2 {
		return None
	}
	if v, ok := names[m[1]]; ok {
		return v
	}
	return None
}
