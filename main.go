package main

import (
	"go-routing/middleware"
	"go-routing/monster"
	"log"
	"net/http"
)

func main() {
	router := loadRoutes()

	stack := middleware.CreateStack(
		middleware.Logging,
		middleware.AllowCors,
		middleware.IsAuthed,
		middleware.CheckPermissions,
	)
	server := http.Server{
		Addr:    ":8080",
		Handler: stack(router),
	}

	log.Println("Starting server on port 8080")
	server.ListenAndServe()
}

func loadRoutes() *http.ServeMux {
	router := http.NewServeMux()
	handler := &monster.Handler{}
	router.Handle("POST /monster", middleware.IsAuthenticated(http.HandlerFunc(handler.Create)))
	router.HandleFunc("PUT /monster/{id}", handler.UpdateByID)
	router.HandleFunc("GET /monster/{id}", handler.FindByID)

	v1 := http.NewServeMux()
	v1.Handle("/v1/", http.StripPrefix("/v1", router))

	// return v1

	adminRouter := http.NewServeMux()
	adminRouter.HandleFunc("DELETE /monster/{id}", handler.DeleteByID)
	adminRouter.HandleFunc("PATCH /monster/{id}", handler.PatchByID)
	adminRouter.HandleFunc("OPTIONS /monster", handler.Options)

	router.Handle("/", middleware.EnsureAdmin(adminRouter))
	return router
}
