package infra_template

import "strings"

const redisLikeCacheInfraTemplate = `package cache_infra

import (
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

type (
	__IFACE__ interface {
		Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
		Get(ctx context.Context, key string) (string, error)
		Delete(ctx context.Context, key string) error
	}
	__STRUCT__ struct {
		__FIELD__ *redis.Client
		logger     zerolog.Logger
	}
)

func __CTOR__(__FIELD__ *redis.Client, logger zerolog.Logger) __IFACE__ {
	return &__STRUCT__{
		__FIELD__: __FIELD__,
		logger:     logger,
	}
}

func (r *__STRUCT__) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	err := r.__FIELD__.Set(ctx, key, value, expiration).Err()
	if err != nil {
		r.logger.Error().Err(err).Str("key", key).Msg("failed to set value in __LABEL__")
		return err
	}
	return nil
}

func (r *__STRUCT__) Get(ctx context.Context, key string) (string, error) {
	val, err := r.__FIELD__.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			r.logger.Warn().Str("key", key).Msg("key not found in __LABEL__")
			return "", err
		}
		r.logger.Error().Err(err).Str("key", key).Msg("failed to get value from __LABEL__")
		return "", err
	}
	return val, nil
}

func (r *__STRUCT__) Delete(ctx context.Context, key string) error {
	err := r.__FIELD__.Del(ctx, key).Err()
	if err != nil {
		r.logger.Error().Err(err).Str("key", key).Msg("failed to delete key from __LABEL__")
		return err
	}
	return nil
}
`

func redisLikeCacheInfra(iface, ctor, structName, field, label string) string {
	return strings.NewReplacer(
		"__IFACE__", iface,
		"__CTOR__", ctor,
		"__STRUCT__", structName,
		"__FIELD__", field,
		"__LABEL__", label,
	).Replace(redisLikeCacheInfraTemplate)
}

var (
	RedisInfraTemplate     = redisLikeCacheInfra("RedisInfra", "NewRedisCache", "redisInfra", "redisClient", "redis")
	DragonFlyInfraTemplate = redisLikeCacheInfra("DragonflyInfra", "NewDragonflyCache", "dragonflyInfra", "dragonflyClient", "dragonfly")
	RedictInfraTemplate    = redisLikeCacheInfra("RedictInfra", "NewRedictCache", "redictInfra", "redictClient", "redict")
)

const ValkeyInfraTemplate = `
package cache_infra

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/valkey-io/valkey-go"
	"github.com/valkey-io/valkey-go/valkeycompat"
)

type (
	ValkeyInfra interface {
		Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
		Get(ctx context.Context, key string) (string, error)
		Delete(ctx context.Context, key string) error
	}
	valkeyInfra struct {
		valkeyClient valkeycompat.Cmdable
		logger       zerolog.Logger
	}
)

func NewValkeyCache(valkeyClient valkey.Client, logger zerolog.Logger) ValkeyInfra {
	compat := valkeycompat.NewAdapter(valkeyClient)
	if err := compat.Ping(context.Background()).Err(); err != nil {
		logger.Fatal().Err(err).Msg("failed to ping valkey client")
	}
	return &valkeyInfra{
		valkeyClient: compat,
		logger:       logger,
	}
}

func (v *valkeyInfra) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	err := v.valkeyClient.Set(ctx, key, value, expiration).Err()
	if err != nil {
		v.logger.Error().Err(err).Str("key", key).Msg("failed to set value in valkey")
		return err
	}
	return nil
}

func (v *valkeyInfra) Get(ctx context.Context, key string) (string, error) {
	val, err := v.valkeyClient.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil || err == valkey.Nil {
			v.logger.Warn().Str("key", key).Msg("key not found in valkey")
			return "", err
		}
		v.logger.Error().Err(err).Str("key", key).Msg("failed to get value from valkey")
		return "", err
	}
	return val, nil
}

func (v *valkeyInfra) Delete(ctx context.Context, key string) error {
	err := v.valkeyClient.Del(ctx, key).Err()
	if err != nil {
		v.logger.Error().Err(err).Str("key", key).Msg("failed to delete key from valkey")
		return err
	}
	return nil
}
`
