package rest

import (
	"context"
	"net/http"
	"strconv"

	"github.com/golaxo/goqrius"
	"github.com/manuelarte/pagorminator/pagegeneric"
	"github.com/manuelarte/pagorminator/pagepagination"
	"github.com/manuelarte/ptrutils"

	"github.com/manuelarte/gowasp/internal/models"
	"github.com/manuelarte/gowasp/internal/posts"
	"github.com/manuelarte/gowasp/internal/sliceutils"
)

type PostsHandler struct {
	service posts.Service
}

func NewPosts(service posts.Service) PostsHandler {
	return PostsHandler{
		service: service,
	}
}

//nolint:nilerr // oapi-codegen
func (h PostsHandler) GetPostByID(
	ctx context.Context,
	request GetPostByIDRequestObject,
) (GetPostByIDResponseObject, error) {
	post, err := h.service.GetByID(ctx, request.PostID)
	if err != nil {
		return GetPostByID400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error retrieving the post",
		}, nil
	}

	return GetPostByID200JSONResponse{Body: postToDto(&post)}, nil
}

//nolint:nilerr // oapi-codegen
func (h PostsHandler) GetPosts(ctx context.Context, request GetPostsRequestObject) (GetPostsResponseObject, error) {
	params := request.Params
	q, err := goqrius.Parse(ptrutils.DerefOr(params.Q, ""))
	if err != nil {
		return GetPosts400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error parsing the q parameter",
		}, nil
	}

	pageRequest, err := pagepagination.New(
		ptrutils.DerefOr(params.Page, 0),
		ptrutils.DerefOr(params.Size, defaultPageRequestSize),
		orderFrom(ptrutils.DerefOr(params.Sort, PostedAtdesc)),
	)
	if err != nil {
		return GetPosts400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error creating the page request",
		}, nil
	}
	postPage, err := h.service.GetAll(ctx, q, pageRequest)
	if err != nil {
		return GetPosts400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error retrieving the posts page",
		}, nil
	}
	dto := postPageRequestToDTO(postPage, pageRequest)

	return GetPosts200JSONResponse(dto), nil
}

func orderFrom(sortingCriteria GetPostsParamsSort) pagegeneric.Order {
	switch sortingCriteria {
	case PostedAtasc:
		return pagegeneric.Asc("posted_at")
	case PostedAtdesc:
		return pagegeneric.Desc("posted_at")
	case Titleasc:
		return pagegeneric.Asc("title")
	case Titledesc:
		return pagegeneric.Desc("title")
	default:
		return pagegeneric.Desc("posted_at")
	}
}

func postPageRequestToDTO(posts []*models.Post, pageRequest *pagepagination.Pagination) PagePosts {
	totalElements, _ := pageRequest.TotalElements()

	return PagePosts{
		UnderscoreMetadata: PageMetadata{
			Page:       pageRequest.Page(),
			Size:       pageRequest.Size(),
			TotalCount: int(totalElements),
			TotalPages: pageRequest.TotalPages(),
		},
		Data: sliceutils.Transform(posts, postToDto),
	}
}

func postToDto(post *models.Post) Post {
	return Post{
		//#nosec G115
		Self:      Paths{}.GetPostByIDEndpoint.Path(strconv.Itoa(int(post.ID))),
		Content:   post.Content,
		CreatedAt: post.CreatedAt,
		ID:        post.ID,
		PostedAt:  post.PostedAt,
		Title:     post.Title,
		UserID:    post.UserID,
		UpdatedAt: post.UpdatedAt,
	}
}
