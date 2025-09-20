package controllers

import (
	"database/sql"
	"net/http"

	"github.com/gorilla/mux"
	_ "github.com/m4d4r4666/go-sub/docs"
	"github.com/m4d4r4666/go-sub/internal/handlers"
	"github.com/m4d4r4666/go-sub/internal/repository"
	"github.com/m4d4r4666/go-sub/internal/service"
	"github.com/sirupsen/logrus"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Controller struct {
	router *mux.Router
	logger *logrus.Logger
}

func NewController(db *sql.DB, logger *logrus.Logger) *Controller {
	router := mux.NewRouter()

	subRepo := repository.NewSubscriptionRepo(db, logger)
	subService := service.NewSubService(subRepo, logger)
	subHandler := handlers.NewSubHandler(subService, logger)

	api := router.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/subscriptions", subHandler.CreateSub).Methods("POST")
	api.HandleFunc("/subscriptions/{id}", subHandler.GetSub).Methods("GET")
	api.HandleFunc("/subscriptions/{id}", subHandler.UpdateSub).Methods("PUT")
	api.HandleFunc("/subscriptions/{id}", subHandler.DeleteSub).Methods("DELETE")
	api.HandleFunc("/subscriptions", subHandler.ListSubs).Methods("GET")
	api.HandleFunc("/subsriptions/cost", subHandler.CalculateTotalCost).Methods("GET")

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}).Methods("GET")

	router.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
	))

	router.HandleFunc("/swagger/doc.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.Write([]byte(`{"openapi":"3.0.0","info":{"title":"Subscription Service API","version":"0.1"}}`))
	}).Methods("GET")

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
	})

	return &Controller{
		router: router,
		logger: logger,
	}
}

func (c *Controller) GetRouter() *mux.Router {
	return c.router
}
