package controller

import (
	"net/http"
)

func (c *Controller) HandlerHellowWorld(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	c.serviceContainer.Printer.Print(w, "Hello World!")
}

func (c *Controller) HandlerLogger(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	c.serviceContainer.Printer.Print(w, "Logged")
}

func (c *Controller) HandlerAuth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	c.serviceContainer.Printer.Print(w, "Authorization")
}

func (c *Controller) HandlerAuth2(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	c.serviceContainer.Printer.Print(w, "Authorization 2")
}

func (c *Controller) HandlerNotFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	c.serviceContainer.Printer.Print(w, "404 Not Found")
}
