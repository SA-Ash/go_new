package routes

import (
	"net/http"

	"github.com/SA-Ash/golang_new/internal/handlers"
)

func SetupHealthRoute(mux *http.ServeMux, handler *handlers.Handler){
	mux.HandleFunc("/health", handler.Health())
}
