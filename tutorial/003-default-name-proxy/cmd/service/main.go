package main

import (
	"fmt"

	"github.com/noPerfection/service"
)

const (
	configPath  = "noPerfection.json"
	serviceName = "hello-world"
)

func main() {
	// aiService, err := service.NewAiService()
	// if err != nil {
	// 	panic(err)
	// }
	// if err := aiService.Start(); err != nil {
	// 	panic(err)
	// }
	app, err := service.New(serviceName)
	if err != nil {
		panic(err)
	}

	if err := app.SetCommandDeps(service.Dependency{
		Name: "hello",
		Proxies: []string{
			"pkg:$?var=services[name:default-name-proxy]",
		},
	}); err != nil {
		panic(err)
	}

	// if err := app.SetHandlerDeps(service.Dependency{
	// 	Name:       service.ServiceManagerCategory,
	// 	Extensions: []string{service.AiServiceName},
	// }); err != nil {
	// 	panic(err)
	// }

	if err := app.Route("hello", onHello); err != nil {
		panic(err)
	}

	if err := app.Start(); err != nil {
		panic(err)
	}
	defer app.Stop()

	fmt.Println("hello-world service listening on localhost:8000")
	fmt.Println("default-name-proxy dependency configured by command deps")

	app.Wait()
}

func onHello(req service.RequestInterface) service.ReplyInterface {
	name, err := req.RouteParameters().StringValue("name")
	if err != nil || name == "" {
		return req.Fail("name is required")
	}

	return req.Ok(service.NewKeyValue().Set("message", "hello "+name))
}
