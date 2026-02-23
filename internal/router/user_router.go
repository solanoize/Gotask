package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/solanoize/gotask/internal/config"
	"github.com/solanoize/gotask/internal/handler"
	"github.com/solanoize/gotask/internal/middleware"
	"github.com/solanoize/gotask/internal/repository"
	"github.com/solanoize/gotask/internal/service"
)

type IUserRouter interface {
	Routes() *chi.Mux
	Init()
}

type userRouter struct {
	Router  *chi.Mux
	Repo    repository.IUserRepository
	Service service.IUserService
	Handler handler.IUserHandler
	Config  config.IAppConfig
}

func (u *userRouter) Init() {
	u.Repo = repository.NewUserRepository(u.Config)
	u.Service = service.NewUserService(u.Repo, u.Config)
	u.Handler = handler.NewUserHandler(u.Service)
}

func (u *userRouter) Routes() *chi.Mux {
	u.Router.Group(func(r chi.Router) {
		r.With(middleware.AuthMiddleware(u.Config.GetLogger())).Get("/private", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Ini route protected!"))
		})
		r.Post("/register", u.Handler.Register)
		r.Post("/login", u.Handler.Login)
	})

	return u.Router
}

func NewUserRouter(config config.IAppConfig) IUserRouter {
	var userRouter IUserRouter = &userRouter{Config: config, Router: chi.NewRouter()}
	userRouter.Init()

	return userRouter
}
