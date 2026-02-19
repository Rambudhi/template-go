package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"templateweb/internal/infrastructure/container"
	"templateweb/internal/server/http"
	"templateweb/internal/worker"
)

// NOTE: these will be filled by CI/CD
var (
	VersionCommit string = ""
	VersionBranch string = ""
	BuildTime     string = ""
)

const banner = `
 _________________________________________
/ Template Golang Web. Change this in the \
\ main.go, sir                            /
 ----------------------------------------- 
        \   ^__^
         \  (oo)\_______
            (__)\       )\/\
                ||----w |
                ||     ||
`

func main() {
	if tz := os.Getenv("TZ"); tz != "" {
		var err error
		location, err := time.LoadLocation(tz)
		if err == nil {
			time.Local = location
		}
	}

	fmt.Print(banner)

	appContext, cancelAppContext := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGKILL)
	container := container.New(appContext, VersionCommit)

	httpServer := http.StartServer(appContext, container)
	kafkaWorker := worker.StartWorker(appContext, container)

	// Wait for Ctrl+C
	<-appContext.Done()

	cancelAppContext()

	httpServer.Shutdown(context.Background())
	kafkaWorker.Shutdown(context.Background())
	container.Cleanup(context.Background())
}
