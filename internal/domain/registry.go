package domain

import (
	cache_template "github.com/daffadon/fndn/internal/template/cache"
	config_template "github.com/daffadon/fndn/internal/template/config"
	database_template "github.com/daffadon/fndn/internal/template/database"
	domain_template "github.com/daffadon/fndn/internal/template/domain"
	framework_template "github.com/daffadon/fndn/internal/template/framework"
	infra_template "github.com/daffadon/fndn/internal/template/infra"
	mq_template "github.com/daffadon/fndn/internal/template/mq"
	objectstorage_template "github.com/daffadon/fndn/internal/template/object_storage"
)

type FrameworkSpec struct {
	Name                string
	Label               string
	Template            string
	HandlerTemplate     string
	HTTPHandlerTemplate string
	DIInit              string
	DetectSymbol        string
	ServerImport        string
	RouterImportModule  bool
	RouterType          string
	HandlerExpr         string
}

type DatabaseSpec struct {
	Name            string
	Label           string
	Template        string
	YAML            string
	Docker          string
	DIKey           string
	QuerierTemplate string
	DetectSymbol    string
	ServerImport    string
	ServerInstance  string
	ServerClose     string
}

type MQSpec struct {
	Name             string
	Label            string
	Template         string
	YAML             string
	ExtraYAML        string
	Docker           string
	DockerVolume     string
	DIInfra          string
	DIProvideSnippet string
	InfraFileName    string
	InfraTemplate    string
	ConfigFileName   string
	ConfigTemplate   string
	DetectSymbol     string
	ServerImport     string
	ServerInstance   string
	ServerClose      string
}

type CacheSpec struct {
	Name           string
	Label          string
	Template       string
	YAML           string
	Docker         string
	DockerVolume   string
	DIConnection   string
	DIInfra        string
	InfraFileName  string
	InfraTemplate  string
	ConfigFileName string
	ConfigTemplate string
	DetectSymbol   string
	ServerImport   string
	ServerInstance string
	ServerClose    string
}

type StorageSpec struct {
	Name           string
	Label          string
	Template       string
	YAML           string
	Docker         string
	DockerVolume   string
	DIConnection   string
	DIInfra        string
	InfraFileName  string
	InfraTemplate  string
	ConfigFileName string
	ConfigTemplate string
	DetectSymbol   string
}

var frameworkSpecs = []FrameworkSpec{
	{
		Name: "gin", Label: "Gin",
		Template:            framework_template.GinConfigTemplate,
		HandlerTemplate:     domain_template.GinTodoHandlerTemplate,
		HTTPHandlerTemplate: domain_template.GinHTTPHandlerTemplate,
		DIInit:              "NewHTTPGin", DetectSymbol: "NewHTTPGin",
		ServerImport: `"github.com/gin-gonic/gin"`,
		RouterType:   "*gin.Engine", HandlerExpr: "r",
	},
	{
		Name: "chi", Label: "Chi",
		Template:            framework_template.ChiConfigTemplate,
		HandlerTemplate:     domain_template.ChiTodoHandlerTemplate,
		HTTPHandlerTemplate: domain_template.ChiHTTPHandlerTemplate,
		DIInit:              "NewHTTPChi", DetectSymbol: "NewHTTPChi",
		ServerImport: `"github.com/go-chi/chi/v5"`,
		RouterType:   "*chi.Mux", HandlerExpr: "r",
	},
	{
		Name: "echo", Label: "Echo",
		Template:            framework_template.EchoConfigTemplate,
		HandlerTemplate:     domain_template.EchoTodoHandlerTemplate,
		HTTPHandlerTemplate: domain_template.EchoHTTPHandlerTemplate,
		DIInit:              "NewHTTPEcho", DetectSymbol: "NewHTTPEcho",
		ServerImport: `"github.com/labstack/echo/v4"`,
		RouterType:   "*echo.Echo", HandlerExpr: "r",
	},
	{
		Name: "fiber", Label: "Fiber",
		Template:            framework_template.FiberConfigTemplate,
		HandlerTemplate:     domain_template.FiberTodoHandlerTemplate,
		HTTPHandlerTemplate: domain_template.FiberHTTPHandlerTemplate,
		DIInit:              "NewHTTPFiber", DetectSymbol: "NewHTTPFiber",
		ServerImport: `"github.com/gofiber/fiber/v2"
		"github.com/gofiber/fiber/v2/middleware/adaptor"`,
		RouterType: "*fiber.App", HandlerExpr: "adaptor.FiberApp(r)",
	},
	{
		Name: "gorilla/mux", Label: "Gorilla/mux",
		Template:            framework_template.GorillaMuxConfigTemplate,
		HandlerTemplate:     domain_template.GorillaTodoHandlerTemplate,
		HTTPHandlerTemplate: domain_template.GorillaHTTPHandlerTemplate,
		DIInit:              "NewHTTPMux", DetectSymbol: "NewHTTPMux",
		ServerImport: `"github.com/gorilla/mux"`, RouterImportModule: true,
		RouterType: "*mux.Router", HandlerExpr: "router.WrapWithCorsAndLogger(r)",
	},
}

var databaseSpecs = []DatabaseSpec{
	{
		Name: "postgresql", Label: "Postgresql",
		Template: database_template.PostgresqlConfigTemplate,
		YAML:     config_template.PostresqlYamlConfigTemplate,
		Docker:   database_template.DockerComposePostgresqlConfigTemplate,
		DIKey:    "NewPostgresqlConn", QuerierTemplate: infra_template.QuerierPgxInfraTemplate,
		DetectSymbol: "NewPostgresqlConn",
		ServerImport: `"github.com/jackc/pgx/v5/pgxpool"`, ServerInstance: "*pgxpool.Pool", ServerClose: "db.Close()",
	},
	{
		Name: "mariadb", Label: "MariaDB",
		Template: database_template.MariaDBConfigTemplate,
		YAML:     config_template.MariaDBYamlConfigTemplate,
		Docker:   database_template.DockerComposeMariaDBConfigTemplate,
		DIKey:    "NewMariaDBConn", QuerierTemplate: infra_template.QuerierMariaDBInfraTemplate,
		DetectSymbol: "NewMariaDBConn",
		ServerImport: `"database/sql"`, ServerInstance: "*sql.DB", ServerClose: "db.Close()",
	},
	{
		Name: "clickhouse", Label: "ClickHouse",
		Template: database_template.ClickHouseConfigTemplate,
		YAML:     config_template.ClickHouseYamlConfigTemplate,
		Docker:   database_template.DockerComposeClickHouseConfigTemplate,
		DIKey:    "NewClickhouseConn", QuerierTemplate: infra_template.QuerierClickHouseInfraTemplate,
		DetectSymbol: "NewClickhouseConn",
		ServerImport: `"github.com/ClickHouse/clickhouse-go/v2"`, ServerInstance: "clickhouse.Conn", ServerClose: "db.Close()",
	},
	{
		Name: "mongodb", Label: "MongoDB",
		Template: database_template.MongoDBConfigTemplate,
		YAML:     config_template.MongoDBYamlConfigTemplate,
		Docker:   database_template.DockerComposeMongoDBConfigTemplate,
		DIKey:    "NewMongoDBConn", QuerierTemplate: infra_template.QuerierMongoDBInfraTemplate,
		DetectSymbol: "NewMongoDBConn",
		ServerImport: `"go.mongodb.org/mongo-driver/mongo"`, ServerInstance: "*mongo.Client", ServerClose: "db.Disconnect(context.Background())",
	},
	{
		Name: "ferretdb", Label: "FerretDB",
		Template: database_template.FerretDBConfigTemplate,
		YAML:     config_template.FerretDBYamlConfigTemplate,
		Docker:   database_template.DockerComposeFerretDBConfigTemplate,
		DIKey:    "NewFerretDBConn", QuerierTemplate: infra_template.QuerierMongoDBInfraTemplate,
		DetectSymbol: "NewFerretDBConn",
		ServerImport: `"go.mongodb.org/mongo-driver/mongo"`, ServerInstance: "*mongo.Client", ServerClose: "db.Disconnect(context.Background())",
	},
	{
		Name: "neo4j", Label: "Neo4j",
		Template: database_template.Neo4jConfigTemplate,
		YAML:     config_template.Neo4JYamlConfigTemplate,
		Docker:   database_template.DockerComposeNeo4JConfigTemplate,
		DIKey:    "NewNeoFourJConn", QuerierTemplate: infra_template.QuerierNeo4jInfraTemplate,
		DetectSymbol: "NewNeoFourJConn",
		ServerImport: `"github.com/neo4j/neo4j-go-driver/v5/neo4j"`, ServerInstance: "neo4j.DriverWithContext", ServerClose: "db.Close(context.Background())",
	},
}

var mqSpecs = []MQSpec{
	{
		Name: "nats", Label: "Nats",
		Template: mq_template.NatsConfigTemplate,
		YAML:     config_template.NatsYamlConfigTemplate, ExtraYAML: config_template.JetstreamConfigTemplate,
		Docker: mq_template.DockerComposeNatsConfigTemplate, DockerVolume: mq_template.DockerComposeNatsVolumeTemplate,
		DIInfra: "NewJetstreamInfra",
		DIProvideSnippet: `
			// mq client connection
			if err := container.Provide(mq.NewNatsConnection); err != nil {
				panic("Failed to provide mq connection: " + err.Error())
			}
			// jetstream connection
			if err := container.Provide(jetstream.New); err != nil {
				panic("Failed to provide jetstream instance: " + err.Error())
			}
		`,
		InfraFileName: "/jetstream_infra.go", InfraTemplate: infra_template.JetstreamInfraTemplate,
		ConfigFileName: "/nats-server.conf", ConfigTemplate: mq_template.NatsConfigFileTemplate,
		DetectSymbol: "NewNatsConnection",
		ServerImport: `"github.com/nats-io/nats.go"`, ServerInstance: "mq *nats.Conn,",
		ServerClose: `
			defer func() {
				if err := mq.Drain(); err != nil {
					logger.Error().Err(err).Msg("Failed to close mq client connection")
				}
			}()`,
	},
	{
		Name: "rabbitmq", Label: "RabbitMQ",
		Template: mq_template.RabbitMQConfigTemplate,
		YAML:     config_template.RabbitYamlConfigTemplate,
		Docker:   mq_template.DockerComposeRabbitMQConfigTemplate, DockerVolume: mq_template.DockerComposeRabbitVolumeTemplate,
		DIInfra: "NewRabbitMQInfra",
		DIProvideSnippet: `
			// mq client connection
			if err := container.Provide(mq.NewRabbitMQConnection); err != nil {
				panic("Failed to provide mq connection: " + err.Error())
			}
		`,
		InfraFileName: "/rabbitmq_infra.go", InfraTemplate: infra_template.RabbitMQInfraTemplate,
		ConfigFileName: "/definition.json", ConfigTemplate: mq_template.RabbitMQConfigFileTemplate,
		DetectSymbol: "NewRabbitMQConnection",
		ServerImport: `amqp "github.com/rabbitmq/amqp091-go"`, ServerInstance: "mq *amqp.Connection,",
		ServerClose: `
			defer func() {
				if err := mq.Close(); err != nil {
					logger.Error().Err(err).Msg("Failed to close mq client connection")
				}
			}()`,
	},
	{
		Name: "kafka", Label: "Kafka",
		Template: mq_template.KafkaConfigTemplate,
		YAML:     config_template.KafkaYamlConfigTemplate,
		Docker:   mq_template.DockerComposeKafkaConfigTemplate, DockerVolume: mq_template.DockerComposeKafkaVolumeTemplate,
		DIInfra: "NewKafkaInfra",
		DIProvideSnippet: `
			// mq client connection
			if err := container.Provide(mq.NewKafkaConnection); err != nil {
				panic("Failed to provide mq connection: " + err.Error())
			}
		`,
		InfraFileName: "/kafka_infra.go", InfraTemplate: infra_template.KafkaMQInfraTemplate,
		ConfigFileName: "/jaas.conf", ConfigTemplate: mq_template.KafkaConfigFileTemplate,
		DetectSymbol: "NewKafkaConnection",
		ServerImport: `"github.com/segmentio/kafka-go"`, ServerInstance: "mq *kafka.Conn,",
		ServerClose: `
			defer func() {
				if err := mq.Close(); err != nil {
					logger.Error().Err(err).Msg("Failed to close mq client connection")
				}
			}()`,
	},
	{
		Name: "amazon sqs", Label: "Amazon SQS",
		Template: mq_template.AmazonSQSConfigTemplate,
		YAML:     config_template.AmazonSQSConfigTemplate,
		DIInfra:  "NewSQSInfra",
		DIProvideSnippet: `
			// mq client connection
			if err := container.Provide(mq.NewSQSConnection); err != nil {
				panic("Failed to provide mq connection: " + err.Error())
			}
		`,
		InfraFileName: "/sqs_infra.go", InfraTemplate: infra_template.AmazonSQSInfratemplate,
		DetectSymbol: "NewSQSConnection",
		ServerImport: `"github.com/aws/aws-sdk-go-v2/service/sqs"`, ServerInstance: "mq *sqs.Client,",
	},
}

var cacheSpecs = []CacheSpec{
	{
		Name: "redis", Label: "Redis",
		Template: cache_template.RedisConfigTemplate,
		YAML:     config_template.RedisYamlConfigTemplate,
		Docker:   cache_template.DockerComposeRedisConfigTemplate, DockerVolume: cache_template.DockerComposeRedisVolumeTemplate,
		DIConnection: "NewRedisConnection", DIInfra: "NewRedisCache",
		InfraFileName: "/redis_infra.go", InfraTemplate: infra_template.RedisInfraTemplate,
		DetectSymbol: "NewRedisConnection",
		ServerImport: `"github.com/redis/go-redis/v9"`, ServerInstance: "*redis.Client",
		ServerClose: `defer func() {
				if err := cache.Close(); err != nil {
					logger.Error().Err(err).Msg("Failed to close cache connection")
				}
			}()`,
	},
	{
		Name: "valkey", Label: "Valkey",
		Template: cache_template.ValkeyConfigTemplate,
		YAML:     config_template.ValkeyYamlConfigTemplate,
		Docker:   cache_template.DockerComposeValkeyConfigTemplate, DockerVolume: cache_template.DockerComposeValkeyVolumeTemplate,
		DIConnection: "NewValkeyConnection", DIInfra: "NewValkeyCache",
		InfraFileName: "/valkey_infra.go", InfraTemplate: infra_template.ValkeyInfraTemplate,
		ConfigFileName: "/valkey.acl", ConfigTemplate: cache_template.ValkeyConfigFileTemplate,
		DetectSymbol: "NewValkeyConnection",
		ServerImport: `"github.com/valkey-io/valkey-go"`, ServerInstance: "valkey.Client",
		ServerClose: "defer cache.Close()",
	},
	{
		Name: "dragonfly", Label: "Dragonfly",
		Template: cache_template.DragonflyConfigTemplate,
		YAML:     config_template.DragonFlyYamlConfigTemplate,
		Docker:   cache_template.DockerComposeDragonflyConfigTemplate, DockerVolume: cache_template.DockerComposeDragonflyVolumeTemplate,
		DIConnection: "NewDragonflyConnection", DIInfra: "NewDragonflyCache",
		InfraFileName: "/dragonfly_infra.go", InfraTemplate: infra_template.DragonFlyInfraTemplate,
		DetectSymbol: "NewDragonflyConnection",
		ServerImport: `"github.com/redis/go-redis/v9"`, ServerInstance: "*redis.Client",
		ServerClose: `defer func() {
				if err := cache.Close(); err != nil {
					logger.Error().Err(err).Msg("Failed to close cache connection")
				}
			}()`,
	},
	{
		Name: "redict", Label: "Redict",
		Template: cache_template.RedictConfigTemplate,
		YAML:     config_template.RedictYamlConfigTemplate,
		Docker:   cache_template.DockerComposeRedictConfigTemplate, DockerVolume: cache_template.DockerComposeRedictVolumeTemplate,
		DIConnection: "NewRedictConnection", DIInfra: "NewRedictCache",
		InfraFileName: "/redict_infra.go", InfraTemplate: infra_template.RedictInfraTemplate,
		DetectSymbol: "NewRedictConnection",
		ServerImport: `"github.com/redis/go-redis/v9"`, ServerInstance: "*redis.Client",
		ServerClose: `defer func() {
				if err := cache.Close(); err != nil {
					logger.Error().Err(err).Msg("Failed to close cache connection")
				}
			}()`,
	},
}

var storageSpecs = []StorageSpec{
	{
		Name: "rustfs", Label: "RustFS",
		Template: objectstorage_template.RustfsConfigTemplate,
		YAML:     config_template.RustfsYamlConfigTemplate,
		Docker:   objectstorage_template.DockerComposeRustfsConfigTemplate, DockerVolume: objectstorage_template.DockerComposeRustfsVolumeTemplate,
		DIConnection: "NewRustfsConnection", DIInfra: "NewRustfsInfra",
		InfraFileName: "/rustfs.go", InfraTemplate: infra_template.RustfsInfraTemplate,
		DetectSymbol: "NewRustfsConnection",
	},
	{
		Name: "seaweedfs", Label: "SeaweedFS",
		Template: objectstorage_template.SeaweedfsConfigTemplate,
		YAML:     config_template.SeaweedfsYamlConfigTemplate,
		Docker:   objectstorage_template.DockerComposeSeaweedfsConfigTemplate, DockerVolume: objectstorage_template.DockerComposeSeaweedfsVolumeTemplate,
		DIConnection: "NewSeaweedfsConnection", DIInfra: "NewSeaweedfsInfra",
		InfraFileName: "/seaweedfs.go", InfraTemplate: infra_template.SeaweedInfraTemplate,
		ConfigFileName: "/s3.json", ConfigTemplate: objectstorage_template.SeaweedfsConfigFileTemplate,
		DetectSymbol: "NewSeaweedfsConnection",
	},
	{
		Name: "minio", Label: "MinIO",
		Template: objectstorage_template.MinioConfigTemplate,
		YAML:     config_template.MinioYamlConfigTemplate,
		Docker:   objectstorage_template.DockerComposeMinioConfigTemplate, DockerVolume: objectstorage_template.DockerComposeMinioVolumeTemplate,
		DIConnection: "NewMinioConnection", DIInfra: "NewMinioInfra",
		InfraFileName: "/minio.go", InfraTemplate: infra_template.MinioInfraTemplate,
		DetectSymbol: "NewMinioConnection",
	},
}

var (
	frameworkTemplates      = map[string]string{}
	todoHandlerTemplates    = map[string]string{}
	httpHandlerTemplates    = map[string]string{}
	diFrameworkInits        = map[string]string{}
	databaseTemplates       = map[string]string{}
	yamlDBConfigs           = map[string]string{}
	dockerDBTemplates       = map[string]string{}
	diDBConns               = map[string]string{}
	querierTemplates        = map[string]string{}
	mqTemplates             = map[string]string{}
	yamlMQConfigs           = map[string][2]string{}
	dockerMQTemplates       = map[string][2]string{}
	diMQs                   = map[string][2]string{}
	mqInfraFiles            = map[string][2]string{}
	mqConfigFiles           = map[string][2]string{}
	cacheTemplates          = map[string]string{}
	yamlCacheConfigs        = map[string]string{}
	dockerCacheTemplates    = map[string][2]string{}
	diCacheConns            = map[string][2]string{}
	inMemoryInfraFiles      = map[string][2]string{}
	cacheConfigFiles        = map[string][2]string{}
	objectStorageTemplates  = map[string]string{}
	yamlOSConfigs           = map[string]string{}
	dockerOSTemplates       = map[string][2]string{}
	diOSConns               = map[string][2]string{}
	objectStorageInfraFiles = map[string][2]string{}
	storageConfigFiles      = map[string][2]string{}

	frameworkDetectSymbols = map[string]string{}
	databaseDetectSymbols  = map[string]string{}
	mqDetectSymbols        = map[string]string{}
	cacheDetectSymbols     = map[string]string{}
	storageDetectSymbols   = map[string]string{}

	frameworkByName = map[string]FrameworkSpec{}
	databaseByName  = map[string]DatabaseSpec{}
	mqByName        = map[string]MQSpec{}
	cacheByName     = map[string]CacheSpec{}
	storageByName   = map[string]StorageSpec{}
)

func init() {
	for _, s := range frameworkSpecs {
		frameworkByName[s.Name] = s
		frameworkTemplates[s.Name] = s.Template
		todoHandlerTemplates[s.Name] = s.HandlerTemplate
		httpHandlerTemplates[s.Name] = s.HTTPHandlerTemplate
		diFrameworkInits[s.Name] = s.DIInit
		frameworkDetectSymbols[s.DetectSymbol] = s.Name
	}
	for _, s := range databaseSpecs {
		databaseByName[s.Name] = s
		databaseTemplates[s.Name] = s.Template
		yamlDBConfigs[s.Name] = s.YAML
		dockerDBTemplates[s.Name] = s.Docker
		diDBConns[s.Name] = s.DIKey
		querierTemplates[s.Name] = s.QuerierTemplate
		databaseDetectSymbols[s.DetectSymbol] = s.Name
	}
	for _, s := range mqSpecs {
		mqByName[s.Name] = s
		mqTemplates[s.Name] = s.Template
		yamlMQConfigs[s.Name] = [2]string{s.YAML, s.ExtraYAML}
		dockerMQTemplates[s.Name] = [2]string{s.Docker, s.DockerVolume}
		diMQs[s.Name] = [2]string{s.DIInfra, s.DIProvideSnippet}
		mqInfraFiles[s.Name] = [2]string{s.InfraFileName, s.InfraTemplate}
		if s.ConfigFileName != "" {
			mqConfigFiles[s.Name] = [2]string{s.ConfigFileName, s.ConfigTemplate}
		}
		mqDetectSymbols[s.DetectSymbol] = s.Name
	}
	for _, s := range cacheSpecs {
		cacheByName[s.Name] = s
		cacheTemplates[s.Name] = s.Template
		yamlCacheConfigs[s.Name] = s.YAML
		dockerCacheTemplates[s.Name] = [2]string{s.Docker, s.DockerVolume}
		diCacheConns[s.Name] = [2]string{s.DIConnection, s.DIInfra}
		inMemoryInfraFiles[s.Name] = [2]string{s.InfraFileName, s.InfraTemplate}
		if s.ConfigFileName != "" {
			cacheConfigFiles[s.Name] = [2]string{s.ConfigFileName, s.ConfigTemplate}
		}
		cacheDetectSymbols[s.DetectSymbol] = s.Name
	}
	for _, s := range storageSpecs {
		storageByName[s.Name] = s
		objectStorageTemplates[s.Name] = s.Template
		yamlOSConfigs[s.Name] = s.YAML
		dockerOSTemplates[s.Name] = [2]string{s.Docker, s.DockerVolume}
		diOSConns[s.Name] = [2]string{s.DIConnection, s.DIInfra}
		objectStorageInfraFiles[s.Name] = [2]string{s.InfraFileName, s.InfraTemplate}
		if s.ConfigFileName != "" {
			storageConfigFiles[s.Name] = [2]string{s.ConfigFileName, s.ConfigTemplate}
		}
		storageDetectSymbols[s.DetectSymbol] = s.Name
	}
}

func FrameworkOptions() []string { return labelsOf(frameworkSpecs) }
func DatabaseOptions() []string  { return labelsOfDB(databaseSpecs) }
func MQOptions() []string        { return labelsOfMQ(mqSpecs) }
func CacheOptions() []string     { return labelsOfCache(cacheSpecs) }
func StorageOptions() []string   { return labelsOfStorage(storageSpecs) }

func labelsOf(specs []FrameworkSpec) []string {
	out := make([]string, len(specs))
	for i, s := range specs {
		out[i] = s.Label
	}
	return out
}
func labelsOfDB(specs []DatabaseSpec) []string {
	out := make([]string, len(specs))
	for i, s := range specs {
		out[i] = s.Label
	}
	return out
}
func labelsOfMQ(specs []MQSpec) []string {
	out := make([]string, len(specs))
	for i, s := range specs {
		out[i] = s.Label
	}
	return out
}
func labelsOfCache(specs []CacheSpec) []string {
	out := make([]string, len(specs))
	for i, s := range specs {
		out[i] = s.Label
	}
	return out
}
func labelsOfStorage(specs []StorageSpec) []string {
	out := make([]string, len(specs))
	for i, s := range specs {
		out[i] = s.Label
	}
	return out
}
