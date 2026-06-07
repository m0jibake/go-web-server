package main

import (
	"net/http"
	"log"
	"os/signal"
	"syscall"
	"context"
	"time"
	"os"
	"github.com/m0jibake/go-web-server/internal/app"
	"github.com/m0jibake/go-web-server/internal/middleware"
)

func main () {
	a := app.NewApp()
	mux := http.NewServeMux()
	mux.Handle("/todos", http.HandlerFunc(a.TodosHandler))

	srv := &http.Server{
		Addr:    ":8080",
		Handler: middleware.BasicAuth(middleware.LoggingMiddleware(mux)),
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("forced shutdown:", err)
	}
	log.Println("server stopped cleanly")

}