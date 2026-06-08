package handlers

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) Health () http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		w.Header().Set("content-type", "application/json")
		response := map[string]string{
			"message":"The server is healthy",
		}
		json.NewEncoder(w).Encode(response)
	}
}
