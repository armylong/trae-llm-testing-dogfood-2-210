package user

import (
	"github.com/armylong/trae-llm-testing-dogfood-2-210/internal/business"
	userCs "github.com/armylong/trae-llm-testing-dogfood-2-210/internal/cs/user"
	"github.com/gin-gonic/gin"
)

type DemoController struct {
}

func (c *DemoController) ActionHello(ctx *gin.Context) (res *userCs.DemoMessage, err error) {
	message, err := business.DemoBusiness.GetMessage(ctx)
	if err != nil || message == "" {
		return res, err
	}

	return &userCs.DemoMessage{
		Message: message,
	}, nil
}

func (c *DemoController) ActionSetHello(ctx *gin.Context, request *userCs.DemoMessage) (res *userCs.DemoMessage, err error) {
	message, err := business.DemoBusiness.SetMessage(ctx, request.Message)
	if err != nil || message == "" {
		return res, err
	}

	return &userCs.DemoMessage{
		Message: message,
	}, nil
}
