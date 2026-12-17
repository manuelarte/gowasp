package rest

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
)

type API struct {
	UsersHandler
	PostsHandler
	CommentsHandler
	SessionHandler
	AssistantHandler
}

var _ StrictServerInterface = API{}

func ginContext(ctx context.Context) (*gin.Context, error) {
	c, ok := ctx.(*gin.Context)
	if !ok {
		return nil, errors.New("session requires a gin context")
	}

	return c, nil
}
