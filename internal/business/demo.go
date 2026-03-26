package business

import (
	"context"

	"github.com/armylong/trae-llm-testing-dogfood-2-210/internal/common/config"
	"github.com/armylong/trae-llm-testing-dogfood-2-210/internal/common/webcache"
)

type demoBusiness struct{}

var DemoBusiness = &demoBusiness{}

func (b *demoBusiness) GetMessage(ctx context.Context) (res string, err error) {
	res, err = webcache.RedisClient.Get(ctx, config.DemoMessageCacheKey).Result()
	if err != nil {
		return "", err
	}
	return res, nil
}

func (b *demoBusiness) SetMessage(ctx context.Context, message string) (res string, err error) {
	res, err = webcache.RedisClient.Set(ctx, config.DemoMessageCacheKey, message, 0).Result()
	if err != nil {
		return "", err
	}
	return res, nil
}
