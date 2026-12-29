package cli_mq

import (
	"context"

	"github.com/daffadon/fndn/internal/domain"
	"github.com/daffadon/fndn/internal/ui/cli/main_generate"
)

var options = domain.MQOptions()

func RunGenerateMQConfig() error {
	return main_generate.Run(domain.GeneratorMQ, "Message Queue", options)
}

func RunGenerateMQConfigWithValue(value string) error {
	return main_generate.RunHeadless(context.Background(), domain.GeneratorMQ, "Message Queue", options, value)
}
