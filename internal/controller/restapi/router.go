package restapi

import (
	"net/http"

	v1 "github.com/MaksimovYuriy/ITPS/internal/controller/restapi/v1"
	"github.com/go-chi/chi/v5"
)

func NewRouter(controller *v1.Controller) chi.Router {
	r := chi.NewRouter()

	// Middleware

	// Routes
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})

	r.Route("/users", func(r chi.Router) {
		r.Get("/me", controller.GetCurrentUser)

		r.Get("/", controller.ListUsers)
		r.Get("/{id}", controller.GetUserByID)
		r.Post("/", controller.CreateUser)

		r.Post("/login", controller.LoginUser)
		r.Post("/logout", controller.LogoutUser)
	})

	return r
}
