package route

import (
	"7solution/internal/controller/middleware"
	operationhdl "7solution/internal/controller/service/operation"
	userhdl "7solution/internal/controller/service/user"
	db "7solution/internal/database"
	"7solution/lottery"
	"net/http"

	"github.com/go-chi/chi/v4"

	operationsvc "7solution/internal/core/service/operation"
	usersvc "7solution/internal/core/service/user"
)

// Setup initializes all routes
func Setup() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.LoggingMiddleware)

	userhdl := userhdl.NewService(usersvc.NewService(db.GetCoreDB()))
	r.Route("/user", func(r chi.Router) {
		r.Post("/register", userhdl.Register)
	})

	operationhdl := operationhdl.NewService(operationsvc.NewService(db.GetCoreDB()))
	r.Route("/operation", func(r chi.Router) {
		r.Use(middleware.JWTAuth)

		r.Get("/list", operationhdl.GetAll)
		r.Post("/create", operationhdl.Create)
		r.Get("/user", operationhdl.GetById)
		r.Put("/user", operationhdl.Update)
		r.Delete("/user", operationhdl.DeleteById)
	})

	// ========== Part2 ==========
	r.Route("/lottery", func(r chi.Router) {
		r.Get("/get", lottery.Get)
		r.Post("/release", lottery.Release)
	})

	return r
}
