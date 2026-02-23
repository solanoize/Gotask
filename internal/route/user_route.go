package route

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/solanoize/gotask/internal/handler"
	"github.com/solanoize/gotask/internal/middleware"
)

type IUserRoute interface {
	MakeRouter() *chi.Mux
}

type userRoute struct {
	Router      *chi.Mux
	UserHandler handler.IUserHandler
	Logger      *log.Logger
}

func (u *userRoute) MakeRouter() *chi.Mux {
	u.Router = chi.NewRouter()

	u.Router.Group(func(r chi.Router) {
		r.With(middleware.AuthMiddleware(u.Logger)).Get("/private", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Ini route protected!"))
		})
		r.Post("/register", u.UserHandler.Register)
		r.Post("/login", u.UserHandler.Login)
	})

	return u.Router
}

func NewUserRoute(logger *log.Logger, userHandler handler.IUserHandler) IUserRoute {
	return &userRoute{
		Logger:      logger,
		UserHandler: userHandler,
	}
}
