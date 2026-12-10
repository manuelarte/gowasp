package rest

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gin-contrib/sessions"

	"github.com/manuelarte/gowasp/internal/api/dtos"
	"github.com/manuelarte/gowasp/internal/users"
)

type SessionHandler struct {
	service users.Service
}

func NewSession(service users.Service) SessionHandler {
	return SessionHandler{service: service}
}

//nolint:nilerr // oapi-codegen
func (s SessionHandler) GetSession(ctx context.Context, _ GetSessionRequestObject) (GetSessionResponseObject, error) {
	c, errGinContext := ginContext(ctx)
	if errGinContext != nil {
		return nil, errGinContext
	}
	session := sessions.Default(c)
	userJSON, ok := session.Get("user").([]byte)
	if !ok {
		return GetSession401JSONResponse{
			Code:    http.StatusUnauthorized,
			Message: "User not logged in",
		}, nil
	}

	var user dtos.UserSession
	if err := json.Unmarshal(userJSON, &user); err != nil {
		return GetSession500JSONResponse{
			Code:    http.StatusInternalServerError,
			Details: err.Error(),
			Message: "Error parsing the user session",
		}, nil
	}

	return GetSession200JSONResponse(sessionToDTO(user)), nil
}
