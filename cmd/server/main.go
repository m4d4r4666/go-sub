package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"
	_ "github.com/m4d4r4666/go-sub/docs"
	"github.com/m4d4r4666/go-sub/internal/config"
	"github.com/m4d4r4666/go-sub/internal/controllers"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg, err := config.LoadConf("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	if cfg.Log.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{})
	}

	conn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", cfg.DB.Host, cfg.DB.Port, cfg.DB.User, cfg.DB.Password, cfg.DB.Name)

	db, err := sql.Open("postgres", conn)
	if err != nil {
		logger.Fatalf("Failed to connect Database: %v", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	logger.Info("DB connected successfully")

	ctr := controllers.NewController(db, logger)

	server := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	logger.Infof("Starting server on %s", server)

	if err := http.ListenAndServe(server, ctr.GetRouter()); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}
