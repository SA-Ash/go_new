package main

import (
	"fmt"
	"log"
	"net/http"
	"github.com/SA-Ash/golang_new/config"
)

func main(){
	config, err := ServerConfig.LoadConfig()

	if err != nil {
		log.Fatalf("Failed to load config %v", err)
	}

	mux := http.NewServeMux()

	serverAddr := fmt.Sprintf("%s", config.ServerPort)

	server := &http.Server{
		Addr : serverAddr,
		Handler : mux, 
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed %v", err)
	}
}

