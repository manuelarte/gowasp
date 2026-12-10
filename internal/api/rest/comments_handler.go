package rest

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/manuelarte/pagorminator/pagepagination"
	"github.com/manuelarte/ptrutils"

	"github.com/manuelarte/gowasp/internal/models"
	"github.com/manuelarte/gowasp/internal/posts/postcomments"
	"github.com/manuelarte/gowasp/internal/sliceutils"
)

const defaultPageRequestSize = 10

type CommentsHandler struct {
	service postcomments.Service
}

func NewComments(service postcomments.Service) CommentsHandler {
	return CommentsHandler{service: service}
}

//nolint:nilerr // oapi-codegen
func (h CommentsHandler) GetPostComments(
	ctx context.Context,
	request GetPostCommentsRequestObject,
) (GetPostCommentsResponseObject, error) {
	params := request.Params
	pageRequest, err := pagepagination.New(
		ptrutils.DerefOr(params.Page, 0),
		ptrutils.DerefOr(params.Size, defaultPageRequestSize),
	)
	if err != nil {
		return GetPostComments400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error creating the page request",
		}, nil
	}

	postComments, err := h.service.GetAllForPostID(ctx, request.PostID, pageRequest)
	if err != nil {
		return GetPostComments400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error getting the post comments",
		}, nil
	}
	csrfToken := uuid.New().String()
	cookie := (&http.Cookie{
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
		Secure:   true,
		Name:     "XSRF-TOKEN", Value: csrfToken, MaxAge: int(time.Hour),
		Path: fmt.Sprintf("/api/posts/%d/comments", request.PostID), Domain: "localhost",
	}).String()

	return GetPostComments200JSONResponse{
		Body:    postPagePostCommentToDTO(postComments, pageRequest),
		Headers: GetPostComments200ResponseHeaders{SetCookie: &cookie, XXSRFTOKEN: &csrfToken},
	}, nil
}

//nolint:nilerr // oapi-codegen
func (h CommentsHandler) PostPostComment(
	ctx context.Context,
	request PostPostCommentRequestObject,
) (PostPostCommentResponseObject, error) {
	if request.Body == nil {
		return PostPostComment400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: "request body is required",
			Message: "Error marshalling the post comment",
		}, nil
	}
	postComment := postCommentNewToDAO(*request.Body, request.PostID, time.Now())
	err := h.service.Create(ctx, &postComment)
	if err != nil {
		return PostPostComment400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error creating the post comment",
		}, nil
	}

	return PostPostComment200JSONResponse(postCommentToDTO(&postComment)), nil
}

func postCommentNewToDAO(dto PostCommentNew, postID uint, postedAt time.Time) models.PostComment {
	return models.PostComment{
		PostedAt: postedAt,
		PostID:   postID,
		UserID:   dto.UserID,
		Comment:  dto.Comment,
	}
}

func postPagePostCommentToDTO(
	postComments []*models.PostComment,
	pageRequest *pagepagination.Pagination,
) PagePostComments {
	totalElements, _ := pageRequest.TotalElements()

	return PagePostComments{
		UnderscoreMetadata: PageMetadata{
			Page:       pageRequest.Page(),
			Size:       pageRequest.Size(),
			TotalCount: int(totalElements),
			TotalPages: pageRequest.TotalPages(),
		},
		Data: sliceutils.Transform(postComments, postCommentToDTO),
	}
}

func postCommentToDTO(x *models.PostComment) PostComment {
	return PostComment{
		Comment: x.Comment, CreatedAt: x.CreatedAt, ID: x.ID, PostID: x.PostID,
		PostedAt: x.PostedAt, UpdatedAt: x.UpdatedAt, UserID: x.UserID,
	}
}
