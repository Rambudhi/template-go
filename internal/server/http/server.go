package http

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/labstack/gommon/color"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"templateweb/internal/infrastructure/container"
	"templateweb/internal/pkg/log"
	"templateweb/internal/server/handler"
)

type Server struct {
	httpHandle *http.Server
}

func StartServer(appContext context.Context, container *container.Container) *Server {
	mode := container.AppConfig.Mode
	switch mode {
	case "production", "prod", "release", "staging":
		gin.SetMode(gin.ReleaseMode)
	case "dev", "development":
		gin.SetMode(gin.DebugMode)
	default:
		color.Println(color.Yellow("⇨ warning: unknown mode: " + mode))
	}
	color.Println(color.Green("⇨ using gin mode: " + gin.Mode()))

	srv := &Server{}
	e := gin.New()

	SetupBasicMiddleware(e, container)
	RegisterCustomValidator()
	handler.SetupRouter(e, container)

	e.UseH2C = true

	// Setup HTTP/2 server
	addr := fmt.Sprintf("%s:%s", container.AppConfig.Address, container.AppConfig.Port)
	srv.httpHandle = &http.Server{
		Addr: addr,
		Handler: h2c.NewHandler(e, &http2.Server{
			MaxConcurrentStreams: 500,
			MaxReadFrameSize:     1048576,
		}),
		BaseContext: wrapContext(appContext),
	}

	// Start server
	go func() {
		color.Println(color.Green("⇨ server started on port: " + container.AppConfig.Port))
		log.Info(appContext, "server started on port: "+container.AppConfig.Port)

		if err := srv.httpHandle.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(appContext, "Server failed: "+err.Error())
		}
	}()

	return srv
}

func (srv *Server) Shutdown(ctx context.Context) {
	// Shutdown
	log.Info(context.Background(), "shutting down server")
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// call cleanup
	srv.httpHandle.Shutdown(shutdownCtx)
	log.Info(context.Background(), "h2c server stopped")
}

func wrapContext(ctx context.Context) func(l net.Listener) context.Context {
	return func(l net.Listener) context.Context {
		return ctx
	}
}
