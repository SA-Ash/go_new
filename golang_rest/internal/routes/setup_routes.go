package routes

import (
	"net/http"

	"github.com/SA-Ash/golang_new/internal/handlers"
)
func SetupRoutes(mux *http.ServeMux, handler *handlers.Handler){
	SetupHealthRoute(mux, handler)
}
