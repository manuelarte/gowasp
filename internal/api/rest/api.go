package rest

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
)

type API struct {
	UsersHandler
	PostsHandler
	CommentsHandler
	SessionHandler
}

var _ StrictServerInterface = API{}

func ginContext(ctx context.Context) (*gin.Context, error) {
	c, ok := ctx.(*gin.Context)
	if !ok {
		return nil, fmt.Errorf("session requires a gin context")
	}
	return c, nil
}
