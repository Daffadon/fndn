package cli_mq

import (
	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

func RunGenerateMQConfig() error {
	return main_generate.Run(domain.GeneratorMQ, "Message Queue", []string{"Nats", "RabbitMQ", "Kafka", "Amazon SQS"})
}
