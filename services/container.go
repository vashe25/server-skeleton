package services

import "srv/services/printer"

type ServiceContainer struct {
	Printer printer.Printer
}

func Init() *ServiceContainer {
	return &ServiceContainer{
		Printer: printer.NewPrinter(),
	}
}
