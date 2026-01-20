package controller

import "srv/services"

type Controller struct {
	serviceContainer *services.ServiceContainer
}

func Init(serviceContainer *services.ServiceContainer) *Controller {
	return &Controller{
		serviceContainer: serviceContainer,
	}
}
