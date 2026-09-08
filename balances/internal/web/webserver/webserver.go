package webserver

import (
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/chi/v5"
)

type WebServer struct {
    Router chi.Router
    WebServerPort string
}

func NewWebServer(webServerPort string) *WebServer {
    router := chi.NewRouter()
    router.Use(middleware.Logger)
    return &WebServer{
        Router: router,
        WebServerPort: webServerPort,
    }
}

func (s *WebServer) Get(path string, handler http.HandlerFunc) {
    s.Router.Get(path, handler)
}

func (s *WebServer) Start() {
    http.ListenAndServe(s.WebServerPort, s.Router)
}