package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ttttstc/Collie/internal/kernel"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:17400", "local HTTP listen address")
	dataPath := flag.String("data", defaultDataPath(), "SQLite database path")
	flag.Parse()

	store, err := kernel.OpenStore(*dataPath)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{Addr: *listen}
	workspaceRoot := filepath.Join(filepath.Dir(*dataPath), "workspaces")
	advisor := kernel.NewLocalCLIAdvisor(store, workspaceRoot, nil)
	taskExecutor := kernel.NewLocalCLITaskExecutor(store, nil)
	multiCA := kernel.NewMultiCAClient(nil)
	kernelServer := kernel.NewServer(
		store,
		kernel.WithShutdown(stop),
		kernel.WithAdvisorGenerator(advisor),
		kernel.WithTaskExecutor(taskExecutor, workspaceRoot),
		kernel.WithMultiCAProvider(multiCA),
	)
	server.Handler = kernelServer.Handler()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	go func() {
		if err := kernel.RunReconciler(ctx, store, 30*time.Second, 10*time.Minute); err != nil {
			log.Printf("Reconciler stopped: %v", err)
		}
	}()

	log.Printf("Collie Kernel listening on %s", *listen)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func defaultDataPath() string {
	if configured := os.Getenv("COLLIE_DATA_PATH"); configured != "" {
		return configured
	}
	configRoot, err := os.UserConfigDir()
	if err != nil {
		return filepath.Join(".", "collie.db")
	}
	return filepath.Join(configRoot, "Collie", "collie.db")
}

func init() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.SetPrefix(fmt.Sprintf("[pid:%d] ", os.Getpid()))
}
