package httpinfra

import (
	"net/http"

	"github.com/BohdanBoriak/boilerplate-go-back/config/container"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/controllers"
	"github.com/go-chi/chi/v5"
)

func TaskRouter(r chi.Router, ctrl controllers.TaskController, authMw func(http.Handler) http.Handler) {
	r.Route("/tasks", func(r chi.Router) {
		r.Use(authMw)

		r.Post("/", ctrl.Save())    // POST /tasks
		r.Get("/", ctrl.FindList()) // GET /tasks
		r.Get("/{id}", ctrl.Find()) // GET /tasks/{id}
	})
}

func UserRouter(r chi.Router, ctrl controllers.UserController, authMw func(http.Handler) http.Handler) {
	r.Route("/users", func(r chi.Router) {
		r.Use(authMw)
	})
}

func AuthRouter(r chi.Router, ctrl controllers.AuthController) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", ctrl.Login())
		r.Post("/register", ctrl.Register())
	})
}

func NewRouter(c container.Container) *chi.Mux {
	r := chi.NewRouter()

	AuthRouter(r, c.Controllers.AuthController)
	UserRouter(r, c.Controllers.UserController, c.Middlewares.AuthMw)
	TaskRouter(r, c.Controllers.TaskController, c.Middlewares.AuthMw)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	return r
}
