package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jeetenderfancraze/students-api/internal/config"
)

func main(){
	
	cfg := config.MustLoad()
	router := http.NewServeMux()
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("Welcome to the homepage"))
	})

	server := http.Server{
		Addr : cfg.Addr,
		Handler: router,
	}

	done := make(chan os.Signal, 1)
	slog.Info("Server started successfully at", slog.String("address", cfg.Addr))

	signal.Notify(done,os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func(){
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("Failed to start the server")
		}
	}()

	

	<-done

	slog.Info("Shutting down the server")

	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server", slog.String("error",err.Error()))
	}
	
	slog.Info("server shutdown successfully")

}