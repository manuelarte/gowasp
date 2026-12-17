package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-contrib/sessions"
	"github.com/manuelarte/pagorminator/pagegeneric"
	"github.com/manuelarte/pagorminator/pagepagination"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"github.com/manuelarte/gowasp/internal/api/dtos"
	"github.com/manuelarte/gowasp/internal/posts"
	"github.com/manuelarte/gowasp/internal/posts/postcomments"
)

type postAssistant interface {
	Ask(ctx context.Context, title, content string, comments []string, question string) (string, error)
}

type AssistantHandler struct {
	posts     posts.Service
	comments  postcomments.Service
	assistant postAssistant
}

func NewAssistant(posts posts.Service, comments postcomments.Service, assistant postAssistant) AssistantHandler {
	return AssistantHandler{posts: posts, comments: comments, assistant: assistant}
}

func (h AssistantHandler) AskPost(ctx context.Context, request AskPostRequestObject) (AskPostResponseObject, error) {
	c, err := ginContext(ctx)
	if err != nil {
		return nil, err
	}
	userJSON, ok := sessions.Default(c).Get("user").([]byte)
	var user dtos.UserSession
	if !ok || json.Unmarshal(userJSON, &user) != nil {
		return AskPost401JSONResponse{Code: http.StatusUnauthorized, Message: "User not logged in"}, nil
	}
	if request.Body == nil || strings.TrimSpace(request.Body.Question) == "" ||
		utf8.RuneCountInString(request.Body.Question) > 2000 {
		return AskPost400JSONResponse{Code: http.StatusBadRequest, Message: "Question must contain 1 to 2000 characters"}, nil
	}
	post, err := h.posts.GetByID(ctx, request.PostID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return AskPost404JSONResponse{Code: http.StatusNotFound, Message: "Post not found"}, nil
	}
	if err != nil {
		logrus.WithError(err).Error("Failed to load post for assistant")
		return AskPost500JSONResponse{Code: http.StatusInternalServerError, Message: "Failed to load post"}, nil
	}
	page, err := pagepagination.New(0, 100, pagegeneric.Desc("created_at"))
	if err != nil {
		return nil, err
	}
	comments, err := h.comments.GetAllForPostID(ctx, request.PostID, page)
	if err != nil {
		logrus.WithError(err).Error("Failed to load comments for assistant")
		return AskPost500JSONResponse{Code: http.StatusInternalServerError, Message: "Failed to load comments"}, nil
	}
	commentTexts := make([]string, 0, len(comments))
	for _, comment := range comments {
		commentTexts = append(commentTexts, comment.Comment)
	}
	answer, err := h.assistant.Ask(ctx, post.Title, post.Content, commentTexts, request.Body.Question)
	if err != nil {
		logrus.WithError(err).Warn("Post assistant failed")
		return AskPost502JSONResponse{Code: http.StatusBadGateway, Message: "Model service unavailable or returned an invalid response"}, nil
	}
	return AskPost200JSONResponse{Answer: answer}, nil
}
