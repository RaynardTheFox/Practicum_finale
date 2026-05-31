package server

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"finale-projecte/pkg/api"
)

const (
	defaultPort = "7540"
	webDir      = "web"
)

// Start запускает HTTP-сервер для раздачи статических файлов фронтенда.
func Start() error {
	port := defaultPort
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		if _, err := strconv.ParseInt(envPort, 10, 32); err == nil {
			port = envPort
		}
	}

	api.Init()
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	addr := ":" + port
	log.Printf("Starting server on http://localhost%s/", addr)
	return http.ListenAndServe(addr, nil)
}
