package main

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/manuelarte/embeddedswagger"
	"github.com/manuelarte/pagorminator"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/manuelarte/gowasp"
	"github.com/manuelarte/gowasp/internal/api/rest"
	"github.com/manuelarte/gowasp/internal/api/viewhtml"
	"github.com/manuelarte/gowasp/internal/config"
	"github.com/manuelarte/gowasp/internal/posts"
	"github.com/manuelarte/gowasp/internal/posts/postcomments"
	"github.com/manuelarte/gowasp/internal/users"
)

func main() {
	// Add a few default environmental attributes that always are included
	defaultAttrs := []slog.Attr{
		slog.String("service", "authService"),
		slog.String("node", "auth-node-1"),
		slog.String("environment", "production"),
	}

	// Create a Logger and apply the Default attrs to the handler
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{AddSource: true}).WithAttrs(defaultAttrs)
	logger := slog.New(handler)
	if err := run(logger); err != nil {
		logger.Error("error running the application", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := env.ParseAs[config.Config]()
	if err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	db, err := config.MigrateDatabase(gowasp.MigrationsFolder)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	defer func(db *sql.DB) {
		_ = db.Close()
	}(db)

	gormDB, err := gorm.Open(sqlite.New(sqlite.Config{Conn: db}), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to open gorm database: %w", err)
	}

	_ = gormDB.Use(pagorminator.PaGorminator{})
	userService := users.NewService(users.NewRepository(gormDB))
	postService := posts.NewService(posts.NewRepository(gormDB))
	postCommentService := postcomments.NewService(postcomments.NewRepository(gormDB))

	r := gin.Default()
	r.ContextWithFallback = true
	r.Use(
		rest.LoggerMiddleware(logger),
		cors.New(configureConfigCors()),
		sessions.Sessions("mysession", cookie.NewStore([]byte("secret"))),
	)
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/web")
	})
	htmlPosts := viewhtml.NewPosts(postService, postCommentService)
	viewhtml.RegisterPostsHandlers(r, htmlPosts)
	if errSwaggerHandlers := registerSwaggerHandlers(r, gowasp.OpenAPI); errSwaggerHandlers != nil {
		return fmt.Errorf("failed to register swagger handlers: %w", errSwaggerHandlers)
	}
	if errRegister := registerWebHandlers(r, gowasp.Web); errRegister != nil {
		return fmt.Errorf("failed to register web handlers: %w", errRegister)
	}

	{
		// Rest API
		restAPI := rest.API{
			UsersHandler:    rest.NewUsers(userService),
			CommentsHandler: rest.NewComments(postCommentService),
			PostsHandler:    rest.NewPosts(postService),
			SessionHandler:  rest.NewSession(userService),
		}
		strictAPI := rest.NewStrictHandlerWithOptions(restAPI, nil, rest.StrictGinServerOptions{
			RequestErrorHandlerFunc: func(c *gin.Context, err error) {
				c.JSON(http.StatusBadRequest, rest.ErrorResponse{
					Code: http.StatusBadRequest, Message: "Invalid request body", Details: err.Error(),
				})
			},
		})
		rest.RegisterHandlers(r, strictAPI)
	}

	err = r.Run(cfg.Address)
	if err != nil {
		return fmt.Errorf("failed to run server: %w", err)
	}

	return nil
}

func registerWebHandlers(r gin.IRouter, webFS fs.FS) error {
	dist, err := fs.Sub(webFS, "web/dist")
	if err != nil {
		return fmt.Errorf("open web distribution: %w", err)
	}
	index, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		return fmt.Errorf("read web index: %w", err)
	}

	files := http.StripPrefix("/web/", http.FileServer(http.FS(dist)))
	handler := func(c *gin.Context) {
		name := strings.TrimPrefix(path.Clean("/"+c.Param("filepath")), "/")
		_, errStat := fs.Stat(dist, name)
		if errors.Is(errStat, fs.ErrNotExist) && path.Ext(name) == "" &&
			name != "assets" && !strings.HasPrefix(name, "assets/") {
			http.ServeContent(c.Writer, c.Request, "index.html", time.Time{}, bytes.NewReader(index))

			return
		}
		files.ServeHTTP(c.Writer, c.Request)
	}
	r.GET("/web/*filepath", handler)
	r.HEAD("/web/*filepath", handler)

	return nil
}

func registerSwaggerHandlers(r gin.IRouter, openAPI []byte) error {
	mux := http.NewServeMux()
	if err := embeddedswagger.Add(embeddedswagger.Config{
		OpenAPI:    openAPI,
		OpenAPIURL: "/docs",
		SwaggerURL: "/swagger",
	}, mux); err != nil {
		return err
	}

	r.GET("/docs", gin.WrapH(mux))
	r.GET("/swagger/*path", gin.WrapH(mux))

	return nil
}

func configureConfigCors() cors.Config {
	configCors := cors.DefaultConfig()
	configCors.AllowOrigins = []string{"http://localhost:3000", "http://localhost:8083", "http://localhost:63342"}
	configCors.AllowCredentials = true
	// TODO(manuelarte): I can't make axios to read the Set-Cookie header, so I'm setting it as a header
	configCors.AddExposeHeaders("X-XSRF-TOKEN")
	configCors.AddAllowMethods("GET, POST, PUT, DELETE, OPTIONS")

	return configCors
}
