package rest

import (
	"context"
	"net/http"
	"strconv"

	"github.com/golaxo/gofieldselect"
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
	fields, errFields := gofieldselect.Parse(ptrutils.DerefOr(request.Params.Fields, ""))
	if errFields != nil {
		return GetPostByID400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: errFields.Error(),
			Message: "fields query parameter not valid",
		}, nil
	}
	post, err := h.service.GetByID(ctx, request.PostID)
	if err != nil {
		return GetPostByID400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: err.Error(),
			Message: "Error retrieving the post",
		}, nil
	}

	return GetPostByID200JSONResponse{Body: postToDto(fields, &post)}, nil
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
	fields, errFields := gofieldselect.Parse(ptrutils.DerefOr(request.Params.Fields, ""))
	if errFields != nil {
		return GetPosts400JSONResponse{
			Code:    http.StatusBadRequest,
			Details: errFields.Error(),
			Message: "fields query parameter not valid",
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
	dto := postPageRequestToDTO(fields, postPage, pageRequest)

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

func postPageRequestToDTO(
	fields gofieldselect.Node,
	posts []*models.Post,
	pageRequest *pagepagination.Pagination,
) PagePosts {
	totalElements, _ := pageRequest.TotalElements()

	return PagePosts{
		UnderscoreMetadata: PageMetadata{
			Page:       pageRequest.Page(),
			Size:       pageRequest.Size(),
			TotalCount: int(totalElements),
			TotalPages: pageRequest.TotalPages(),
		},
		Data: sliceutils.Transform(posts, func(post *models.Post) Post {
			return postToDto(fields, post)
		}),
	}
}

func postToDto(fields gofieldselect.Node, post *models.Post) Post {
	return Post{
		//#nosec G115
		Self:      Paths{}.GetPostByIDEndpoint.Path(strconv.Itoa(int(post.ID))),
		Content:   gofieldselect.Get(fields, "content", new(post.Content)),
		CreatedAt: gofieldselect.Get(fields, "createdAt", new(post.CreatedAt)),
		ID:        gofieldselect.Get(fields, "id", new(post.ID)),
		PostedAt:  gofieldselect.Get(fields, "postedAt", new(post.PostedAt)),
		Title:     gofieldselect.Get(fields, "title", new(post.Title)),
		UserID:    gofieldselect.Get(fields, "userId", new(post.UserID)),
		UpdatedAt: gofieldselect.Get(fields, "updatedAt", new(post.UpdatedAt)),
	}
}
