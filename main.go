package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/solanoize/gotask/internal/config"
	"github.com/solanoize/gotask/internal/entity"
	"github.com/solanoize/gotask/internal/handler"
	"github.com/solanoize/gotask/internal/helpers"
	"github.com/solanoize/gotask/internal/repository"
	"github.com/solanoize/gotask/internal/route"
	"github.com/solanoize/gotask/internal/service"
	"gorm.io/gorm"
)

func main() {
	var err error
	err = godotenv.Load()

	var logger *log.Logger = config.GetLogger()
	var db *gorm.DB = config.GetConnection()
	var router *chi.Mux = chi.NewRouter()

	if err != nil {
		helpers.LogError(err, logger)
		log.Fatal(".env file not found, using system env")
	}

	err = db.AutoMigrate(&entity.User{}, &entity.Profile{})
	if err != nil {
		helpers.LogError(err, logger)
		log.Fatal("Failed to migrate database: ", err)
	}

	var userRepository repository.IUserRepository = repository.NewUserRepository(db)
	var userService service.IUserService = service.NewUserService(logger, userRepository)
	var userHandler handler.IUserHandler = handler.NewUserHandler(userService)
	var userRoute route.IUserRoute = route.NewUserRoute(logger, userHandler)

	router.Mount("/users", userRoute.MakeRouter())

	fmt.Printf("Server running on port %s\n", os.Getenv("SERVER_PORT"))
	http.ListenAndServe(os.Getenv("SERVER_PORT"), router)
}
