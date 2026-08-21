package main

import (
	"fmt"

	"github.com/noPerfection/service"
)

func main() {
	app, err := service.New()
	if err != nil {
		panic(err)
	}

	managerEndpoint := service.NewEndpoint("localhost", 8001)
	err = app.SetEndpoint(managerEndpoint, service.ServiceManagerCategory)
	if err != nil {
		panic(err)
	}

	err = app.Route("hello", onHello)
	if err != nil {
		panic(err)
	}

	err = app.Start()
	if err != nil {
		panic(err)
	}
	defer app.Stop()

	fmt.Println("waiting for hello requests on tcp://localhost:8000")
	fmt.Println("waiting for manager requests on tcp://localhost:8001")
	app.Wait()
}

func onHello(req service.RequestInterface) service.ReplyInterface {
	name, _ := req.RouteParameters().StringValue("name")

	return req.Ok(map[string]interface{}{"message": "hello " + name})
}
