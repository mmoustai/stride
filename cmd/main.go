package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/autopilot3/ap3-helpers-go/proc"

	"github.com/autopilot3/ap3-helpers-go/logger"
	"github.com/autopilot3/ap3-helpers-go/prom"
	"github.com/autopilot3/ap3-reference-api-go/server"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	srv := server.FromEnv(ctx)

	prom.NewMetricsListener(":8087")

	listen := os.Getenv("LISTEN")
	if listen == "" {
		listen = ":8086"
	}

	httpSrv := &http.Server{
		Addr:              listen,
		Handler:           srv,
		ReadHeaderTimeout: 30 * time.Second,
	}

	go func() {
		logger.Infow(context.Background(), fmt.Sprintf("Server HTTP listen on %s", listen), "main", "main")
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalw(context.Background(), fmt.Sprintf("ListenAndServe %s", err), "main", "main")
		}
	}()

	go proc.WaitForTermination(cancel)

	<-ctx.Done()

	graceFullCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(graceFullCtx); err != nil {
		logger.Fatalw(context.Background(), fmt.Sprintf("Server Shutdown Failed %s", err), "main", "main")
	}
	logger.Infow(context.Background(), "Server has gracefully Shutdown", "main", "main")
}
