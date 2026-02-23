package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/solanoize/gotask/internal/config"
	"github.com/solanoize/gotask/internal/handler"
	"github.com/solanoize/gotask/internal/middleware"
	"github.com/solanoize/gotask/internal/repository"
	"github.com/solanoize/gotask/internal/service"
)

type IProfileRouter interface {
	Routes() *chi.Mux
	Init()
}

type profileRouter struct {
	Router            *chi.Mux
	ProfileRepository repository.IProfileRepository
	UserRepoitory     repository.IUserRepository
	Service           service.IProfileService
	Handler           handler.IProfileHandler
	Config            config.IAppConfig
}

func (p *profileRouter) Routes() *chi.Mux {
	p.Router.Group(func(r chi.Router) {
		r.With(middleware.AuthMiddleware(p.Config.GetLogger())).Post("/", p.Handler.Create)
		r.With(middleware.AuthMiddleware(p.Config.GetLogger())).Get("/me", p.Handler.Me)
	})

	return p.Router
}

func (p *profileRouter) Init() {
	p.UserRepoitory = repository.NewUserRepository(p.Config)
	p.ProfileRepository = repository.NewProfileRepository(p.Config)
	p.Service = service.NewProfileService(p.ProfileRepository, p.UserRepoitory, p.Config)
	p.Handler = handler.NewProfileHandler(p.Service)
}

func NewProfileRouter(config config.IAppConfig) IProfileRouter {
	var router IProfileRouter = &profileRouter{Config: config, Router: chi.NewRouter()}
	router.Init()

	return router
}
