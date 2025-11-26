package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gorilla/mux"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/config"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/handlers"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/logger"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/repository"
	"github.com/Guiii-lz/company-crud-go-mongo/internal/service"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	cfg := config.MustLoad()
	log := logger.New(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	clientOpts := options.Client().ApplyURI(cfg.MongoURI)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Sugar().Fatalw("failed to connect to mongo", "error", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Sugar().Fatalw("mongo ping failed", "error", err)
	}
	db := client.Database(cfg.MongoDB)

	companyRepo := repository.NewMongoCompanyRepository(db)
	companySvc := service.NewCompanyService(companyRepo, log.Sugar())
	companyHandler := handlers.NewCompanyHandler(companySvc, log.Sugar())

	r := mux.NewRouter()
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/companies", companyHandler.CreateCompany).Methods("POST")
	api.HandleFunc("/companies", companyHandler.ListCompanies).Methods("GET")
	api.HandleFunc("/companies/{id}", companyHandler.GetCompany).Methods("GET")
	api.HandleFunc("/companies/{id}", companyHandler.UpdateCompany).Methods("PUT")
	api.HandleFunc("/companies/{id}", companyHandler.DeleteCompany).Methods("DELETE")

	// serve static web client
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web/")))

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.AppPort),
		Handler: r,
	}

	go func() {
		log.Sugar().Infof("server listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Sugar().Fatalw("server failed", "err", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Sugar().Info("shutting down server")

	ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Sugar().Fatalw("server shutdown failed", "err", err)
	}
	_ = client.Disconnect(context.Background())
}
