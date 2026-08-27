package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-157/internal/api"
	"github.com/wyw14/cry-157/internal/service"
)

func main() {
	address := flag.String("addr", "127.0.0.1:21257", "")
	dataDir := flag.String("data", "./data", "")
	flag.Parse()
	// The lifetime context governs background run work. It is cancelled only on
	// shutdown so that client disconnects after CreateRun never halt the line.
	lifetimeCtx, lifetimeCancel := context.WithCancel(context.Background())
	defer lifetimeCancel()
	runtime, err := service.BootstrapWithContext(*dataDir, time.Now(), lifetimeCtx)
	if err != nil {
		log.Fatal(err)
	}
	if err = runtime.ValidateInfrastructure(); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *address, Handler: api.NewServer(runtime).Handler(), ReadHeaderTimeout: 5 * time.Second}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		// Stop background run work after the server has drained its requests.
		lifetimeCancel()
	}()
	log.Printf("FeedPellet listening on %s", *address)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
