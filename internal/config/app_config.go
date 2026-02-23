package config

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type IAppConfig interface {
	GetRouter() *chi.Mux
	GetLogger() *log.Logger
	GetDB() *gorm.DB
	Migration(models ...any)
	SetMiddleware(middlewares ...func(*log.Logger) func(http.Handler) http.Handler)
}

type appConfig struct {
	Router *chi.Mux
	Logger *log.Logger
	DB     *gorm.DB
}

func (a *appConfig) SetMiddleware(middlewares ...func(*log.Logger) func(http.Handler) http.Handler) {
	for _, m := range middlewares {
		a.Router.Use(m(a.Logger))
	}
}

func (a *appConfig) Migration(models ...any) {
	if len(models) == 0 {
		log.Println("No models to migrate.")
		return
	}

	if err := a.DB.AutoMigrate(models...); err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}
}

func (a *appConfig) GetDB() *gorm.DB {
	return a.DB
}

func (a *appConfig) GetLogger() *log.Logger {
	return a.Logger
}

func (a *appConfig) GetRouter() *chi.Mux {
	return a.Router
}

func NewAppConfig(db *gorm.DB, logger *log.Logger) IAppConfig {
	return &appConfig{
		DB:     db,
		Logger: logger,
		Router: chi.NewRouter(),
	}
}
