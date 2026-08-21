package main

import (
	"fmt"

	"github.com/noPerfection/service"
)

func main() {
	app, err := service.NewProxy("default-name-proxy")
	if err != nil {
		panic(err)
	}

	if err := app.SetServiceConfig(defaultNameProxyConfig()); err != nil {
		panic(err)
	}

	if err := app.Route(service.AnyCmd, onDefaultName, service.DefaultHandlerCategory); err != nil {
		panic(err)
	}

	if err := app.Start(); err != nil {
		panic(err)
	}
	defer app.Stop()

	fmt.Println("default-name-proxy listening on localhost:8001")

	app.Wait()
}

func defaultNameProxyConfig() service.Config {
	return service.Config{
		Type:      service.ProxyType,
		Name:      "default-name-proxy",
		ModuleUrl: "pkg:golang/github.com/noPerfection/showcase/tutorial/003-default-name-proxy#cmd/proxy",
		Handlers: []service.Handler{
			service.ProxyHandler{
				IndependentHandler: service.IndependentHandler{
					Type:     service.SyncReplierType,
					Category: service.DefaultHandlerCategory,
					Endpoint: service.NewEndpoint("localhost", 8001),
				},
				Routes: []string{"hello"},
			},
			service.IndependentHandler{
				Type:     service.SyncReplierType,
				Category: service.ServiceManagerCategory,
				Endpoint: service.NewEndpoint("localhost", 8002),
			},
		},
	}
}

func onDefaultName(req service.ProxyRequest) service.ProxyReply {
	name, err := req.RouteParameters().StringValue("name")
	if err != nil || name == "" {
		req.RouteParameters().Set("name", "Jonny Dough")
	}

	fmt.Printf("Received the name\n")

	reply, err := req.Forward()
	if err != nil {
		return service.ProxyReply{Reply: *req.Fail(err.Error()).(*service.Reply)}
	}

	return reply
}
