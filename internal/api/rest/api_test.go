package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/golaxo/goqrius"
	"github.com/manuelarte/pagorminator/pagepagination"

	"github.com/manuelarte/gowasp/internal/models"
)

func TestLoggerMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	router := gin.New()
	router.ContextWithFallback = true
	router.Use(LoggerMiddleware(logger))
	router.GET("/", func(c *gin.Context) {
		LoggerFromContext(c).Info("request handled")
	})

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if !strings.Contains(output.String(), "msg=\"request handled\"") {
		t.Fatalf("logger output = %q, want request log", output.String())
	}
}

type testUsers struct{}

func (testUsers) Create(_ context.Context, user *models.User) error {
	user.ID = 42

	return nil
}

func (testUsers) Login(_ context.Context, username, password string) (models.User, error) {
	if username != "alice" || password != "pass" {
		return models.User{}, errors.New("invalid credentials")
	}

	return models.User{ID: 42, Username: username, Password: password}, nil
}

func (testUsers) GetByID(_ context.Context, id uint) (models.User, error) {
	if id != 42 {
		return models.User{}, errors.New("user not found")
	}

	return models.User{ID: id, Username: "alice"}, nil
}

type testPosts struct{}

func (testPosts) GetAll(_ context.Context, _ goqrius.Expression, _ *pagepagination.Pagination) ([]*models.Post, error) {
	return []*models.Post{{ID: 7, Title: "post"}}, nil
}

func (testPosts) GetByID(_ context.Context, id uint) (models.Post, error) {
	if id != 7 {
		return models.Post{}, errors.New("post not found")
	}

	return models.Post{ID: id, Title: "post"}, nil
}

type testComments struct{}

func (testComments) GetAllForPostID(
	_ context.Context, id uint,
	_ *pagepagination.Pagination,
) ([]*models.PostComment, error) {
	return []*models.PostComment{{ID: 8, PostID: id, Comment: "hello"}}, nil
}

func (testComments) Create(_ context.Context, comment *models.PostComment) error {
	comment.ID = 8

	return nil
}

func TestStrictAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sessions.Sessions("mysession", cookie.NewStore([]byte("secret"))))
	api := API{
		UsersHandler: NewUsers(testUsers{}), SessionHandler: NewSession(testUsers{}),
		PostsHandler: NewPosts(testPosts{}), CommentsHandler: NewComments(testComments{}),
	}
	RegisterHandlers(router, NewStrictHandler(api, nil))

	request := func(method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		return rec
	}
	check := func(rec *httptest.ResponseRecorder, status int) map[string]any {
		t.Helper()
		if rec.Code != status {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, status, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("invalid JSON: %v; body = %s", err, rec.Body.String())
		}

		return body
	}

	if body := check(
		request(http.MethodGet, "/api/session", ""),
		http.StatusUnauthorized,
	); body["code"] != float64(http.StatusUnauthorized) {
		t.Fatalf("unexpected session error: %v", body)
	}
	check(request(http.MethodPost, "/api/users/signup", "{"), http.StatusBadRequest)
	check(request(http.MethodPost, "/api/users/login", ""), http.StatusBadRequest)
	check(request(http.MethodPost, "/api/users/login", `{"username":"bad","password":"bad"}`), http.StatusBadRequest)

	signup := request(http.MethodPost, "/api/users/signup", `{"username":"alice","password":"pass"}`)
	if body := check(signup, http.StatusCreated); body["self"] != "/api/users/42" {
		t.Fatalf("unexpected signup response: %v", body)
	}
	cookies := signup.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("signup did not set a session cookie")
	}
	if body := check(request(http.MethodGet, "/api/session", "", cookies...), http.StatusOK); body["username"] != "alice" {
		t.Fatalf("unexpected session response: %v", body)
	}
	logout := request(http.MethodDelete, "/api/users/logout", "", cookies...)
	if logout.Code != http.StatusOK {
		t.Fatalf("logout status = %d", logout.Code)
	}
	check(request(http.MethodGet, "/api/session", "", logout.Result().Cookies()...), http.StatusUnauthorized)

	login := request(http.MethodPost, "/api/users/login", `{"username":"alice","password":"pass"}`)
	if body := check(login, http.StatusOK); body["id"] != float64(42) || body["username"] != "alice" {
		t.Fatalf("unexpected login response: %v", body)
	}
	if len(login.Result().Cookies()) == 0 {
		t.Fatal("login did not set a session cookie")
	}
	check(request(http.MethodGet, "/api/users/42?fields=username", ""), http.StatusOK)
	check(request(http.MethodGet, "/api/users/99", ""), http.StatusBadRequest)
	check(request(http.MethodGet, "/api/posts", ""), http.StatusOK)
	check(request(http.MethodGet, "/api/posts?page=bad", ""), http.StatusBadRequest)
	check(request(http.MethodGet, "/api/posts/7", ""), http.StatusOK)
	if body := check(
		request(http.MethodGet, "/api/posts/99", ""),
		http.StatusBadRequest); body["details"] != "post not found" {
		t.Fatalf("unexpected post error: %v", body)
	}
	comments := request(http.MethodGet, "/api/posts/7/comments", "")
	check(comments, http.StatusOK)
	token := comments.Header().Get("X-Xsrf-Token")
	commentCookies := comments.Result().Cookies()
	if token == "" ||
		len(commentCookies) != 1 ||
		commentCookies[0].Value != token ||
		commentCookies[0].Path != "/api/posts/7/comments" {
		t.Fatalf("unexpected CSRF headers: %v", comments.Header())
	}
	check(request(http.MethodPost, "/api/posts/7/comments", "{"), http.StatusBadRequest)
	comment := check(
		request(
			http.MethodPost,
			"/api/posts/7/comments",
			`{"userId":42,"comment":"hello","csrf":"123e4567-e89b-12d3-a456-426655440000"}`,
		),
		http.StatusOK)
	if comment["postId"] != float64(7) || comment["userId"] != float64(42) || comment["comment"] != "hello" {
		t.Fatalf("unexpected comment response: %v", comment)
	}
}
