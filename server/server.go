package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"srv/controller"
	"srv/router"
	"srv/services"
	"time"
)

func Init() {
	fmt.Println("init service container")
	serviceContainer := services.Init()
	fmt.Println("init controller")
	c := controller.Init(serviceContainer)
	fmt.Println("init router")
	mux := router.Init(c)
	fmt.Println("init server")
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, os.Kill)

	select {
	case err := <-serverErrors:
		fmt.Printf("server error: %v\n", err)
	case sig := <-quit:
		fmt.Printf("got signal %v: shutting down gracefully...\n", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			fmt.Printf("server shutdown failed: %v\n", err)
		} else {
			fmt.Println("server stopped gracefully")
		}
	}
}
