package rest

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

type testAssistant struct {
	t   *testing.T
	err error
}

func (a testAssistant) Ask(_ context.Context, title, _ string, comments []string, question string) (string, error) {
	a.t.Helper()
	if title != "post" || question != "Summarize" || len(comments) != 1 || comments[0] != "hello" {
		a.t.Fatalf("unexpected assistant context: %q, %q, %v", title, question, comments)
	}
	return "summary", a.err
}

func TestAskPost(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sessions.Sessions("mysession", cookie.NewStore([]byte("secret"))))
	api := API{
		UsersHandler: NewUsers(testUsers{}), SessionHandler: NewSession(testUsers{}),
		PostsHandler: NewPosts(testPosts{}), CommentsHandler: NewComments(testComments{}),
		AssistantHandler: NewAssistant(testPosts{}, testComments{}, testAssistant{t: t}),
	}
	RegisterHandlers(router, NewStrictHandler(api, nil))
	request := func(path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	check := func(rec *httptest.ResponseRecorder, status int) {
		t.Helper()
		if rec.Code != status {
			t.Fatalf("status = %d, want %d: %s", rec.Code, status, rec.Body.String())
		}
	}
	check(request("/api/posts/7/ask", `{"question":"Summarize"}`), http.StatusUnauthorized)
	login := request("/api/users/login", `{"username":"alice","password":"pass"}`)
	check(login, http.StatusOK)
	cookies := login.Result().Cookies()
	check(request("/api/posts/7/ask", `{}`, cookies...), http.StatusBadRequest)
	check(request("/api/posts/7/ask", `{"question":"  "}`, cookies...), http.StatusBadRequest)
	check(request("/api/posts/7/ask", `{"question":"`+strings.Repeat("x", 2001)+`"}`, cookies...), http.StatusBadRequest)
	check(request("/api/posts/99/ask", `{"question":"Summarize"}`, cookies...), http.StatusNotFound)
	answer := request("/api/posts/7/ask", `{"question":"Summarize"}`, cookies...)
	check(answer, http.StatusOK)
	if !strings.Contains(answer.Body.String(), `"answer":"summary"`) {
		t.Fatalf("unexpected response: %s", answer.Body.String())
	}

	api.AssistantHandler = NewAssistant(testPosts{}, testComments{}, testAssistant{t: t, err: errors.New("unavailable")})
	failedRouter := gin.New()
	failedRouter.Use(sessions.Sessions("mysession", cookie.NewStore([]byte("secret"))))
	RegisterHandlers(failedRouter, NewStrictHandler(api, nil))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/posts/7/ask",
		strings.NewReader(`{"question":"Summarize"}`))
	req.Header.Set("Content-Type", "application/json")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	failed := httptest.NewRecorder()
	failedRouter.ServeHTTP(failed, req)
	check(failed, http.StatusBadGateway)
}
