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
	"github.com/jeetenderfancraze/students-api/internal/http/handlers/student"
	"github.com/jeetenderfancraze/students-api/internal/storage/sqlite"
)

func main(){
	// config setup
	cfg := config.MustLoad()

	//database setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("storage intizialized successfully", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))
	router := http.NewServeMux()
	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))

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