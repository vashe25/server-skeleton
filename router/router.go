package router

import (
	"net/http"
	"srv/controller"
	"srv/middleware"
)

func Init(c *controller.Controller) *http.ServeMux {

	logger := http.NewServeMux()
	logger.Handle("/logger", http.HandlerFunc(c.HandlerLogger))

	auth := http.NewServeMux()
	auth.Handle("/auth/", http.HandlerFunc(c.HandlerAuth))
	auth.Handle("/auth/2", http.HandlerFunc(c.HandlerAuth2))

	mux := http.NewServeMux()
	mux.Handle("/hello-world", http.HandlerFunc(c.HandlerHellowWorld))
	mux.Handle("/404", http.HandlerFunc(c.HandlerNotFound))
	mux.Handle("/auth/", middleware.With(auth, middleware.Auth))
	mux.Handle("/logger", middleware.With(logger, middleware.Logging))
	return mux
}
