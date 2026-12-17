package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/golaxo/gofieldselect"
	"github.com/manuelarte/ptrutils"

	"github.com/manuelarte/gowasp/internal/api/dtos"
	"github.com/manuelarte/gowasp/internal/models"
	"github.com/manuelarte/gowasp/internal/users"
)

type UsersHandler struct {
	service users.Service
}

func NewUsers(service users.Service) UsersHandler {
	return UsersHandler{service: service}
}

//nolint:nilerr // oapi-codegen
func (h UsersHandler) UserLogin(ctx context.Context, request UserLoginRequestObject) (UserLoginResponseObject, error) {
	logger := LoggerFromContext(ctx)
	if request.Body == nil {
		return UserLogin400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: "request body is required",
			Message: "Failed to marshal user data",
		}, nil
	}
	userDao := userToDAO(*request.Body)
	user, err := h.service.Login(ctx, userDao.Username, userDao.Password)
	if err != nil {
		logger.InfoContext(ctx, "Login attempt failed", "username", userDao.Username)

		return UserLogin400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Login attempt failed",
		}, nil
	}
	c, err := ginContext(ctx)
	if err != nil {
		return nil, err
	}
	session := sessions.Default(c)
	userSession := userToUserSession(user)
	userBytes, err := json.Marshal(userSession) // #nosec G117 -- intentional
	if err != nil {
		return nil, err
	}
	session.Set("user", userBytes)
	err = session.Save()
	if err != nil {
		logger.InfoContext(ctx, "Error saving session", "username", user.Username)

		return UserLogin400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error saving session",
		}, nil
	}
	logger.InfoContext(ctx, "User logged in", "username", user.Username)

	return UserLogin200JSONResponse(sessionToDTO(userSession)), nil
}

func (h UsersHandler) UserLogout(ctx context.Context, _ UserLogoutRequestObject) (UserLogoutResponseObject, error) {
	logger := LoggerFromContext(ctx)
	c, errGinContext := ginContext(ctx)
	if errGinContext != nil {
		return nil, errGinContext
	}
	session := sessions.Default(c)
	sessionUserByte, ok := session.Get("user").([]byte)
	session.Clear()
	if err := session.Save(); err != nil {
		return nil, err
	}
	var user dtos.UserSession
	if !ok {
		return UserLogout200Response{}, nil
	}
	if err := json.Unmarshal(sessionUserByte, &user); err != nil {
		return nil, err
	}
	logger.InfoContext(ctx, "User logged out", "username", user.Username)

	return UserLogout200Response{}, nil
}

//nolint:nilerr // oapi-codegen
func (h UsersHandler) UserSignup(
	ctx context.Context,
	request UserSignupRequestObject,
) (UserSignupResponseObject, error) {
	logger := LoggerFromContext(ctx)
	if request.Body == nil {
		return UserSignup400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: "request body is required",
			Message: "Failed to marshal user data",
		}, nil
	}

	user := userToDAO(*request.Body)
	if err := h.service.Create(ctx, &user); err != nil {
		logger.InfoContext(ctx, "Signup attempt failed", "username", user.Username)
		// TODO(manuelarte): this error can be 400 or 500, depending on what's happening
		return UserSignup400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(), // TODO(manuelarte): we should check if we can send this information or not
			Message: "Failed to register user",
		}, nil
	}
	c, err := ginContext(ctx)
	if err != nil {
		return nil, err
	}
	session := sessions.Default(c)
	userBytes, err := json.Marshal(userToUserSession(user)) // #nosec G117 -- intentional
	if err != nil {
		return nil, err
	}
	session.Set("user", userBytes)
	err = session.Save()
	if err != nil {
		logger.WarnContext(ctx, "Failed to save the user's session", "username", user.Username, "error", err)

		return UserSignup500JSONResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to save the user's session",
		}, nil
	}
	logger.InfoContext(ctx, "Signup completed", "username", user.Username)

	return UserSignup201JSONResponse(userToDTO(gofieldselect.AllIdentifiers{}, user)), nil
}

//nolint:nilerr // oapi-codegen
func (h UsersHandler) GetUserByID(
	ctx context.Context,
	request GetUserByIDRequestObject,
) (GetUserByIDResponseObject, error) {
	fields, errFields := gofieldselect.Parse(ptrutils.DerefOr(request.Params.Fields, ""))
	if errFields != nil {
		return GetUserByID400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: errFields.Error(),
			Message: "fields query parameter not valid",
		}, nil
	}

	user, err := h.service.GetByID(ctx, request.UserID)
	if err != nil {
		return GetUserByID400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error getting the user",
		}, nil
	}

	return GetUserByID200JSONResponse(userToDTO(fields, user)), nil
}

func userToDAO(u UserCredential) models.User {
	return models.User{
		Username: u.Username,
		Password: u.Password,
		IsAdmin:  ptrutils.DerefOr(u.IsAdmin, false),
	}
}

func userToDTO(fields gofieldselect.Node, u models.User) User {
	return User{
		CreatedAt: gofieldselect.Get(fields, "createdAt", new(u.CreatedAt)),
		//#nosec G115
		Self:      Paths{}.GetUserByIDEndpoint.Path(strconv.Itoa(int(u.ID))),
		ID:        gofieldselect.Get(fields, "id", new(u.ID)),
		IsAdmin:   gofieldselect.Get(fields, "isAdmin", new(u.IsAdmin)),
		Password:  gofieldselect.Get(fields, "password", new(u.Password)),
		UpdatedAt: gofieldselect.Get(fields, "updatedAt", new(u.UpdatedAt)),
		Username:  gofieldselect.Get(fields, "username", new(u.Username)),
	}
}

func userToUserSession(u models.User) dtos.UserSession {
	return dtos.UserSession{
		ID:       u.ID,
		Username: u.Username,
		Password: u.Password,
		IsAdmin:  u.IsAdmin,
	}
}

func sessionToDTO(u dtos.UserSession) UserSession {
	return UserSession{ID: u.ID, Username: u.Username, Password: u.Password, IsAdmin: u.IsAdmin}
}
