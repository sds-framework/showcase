package main

import (
	"fmt"

	"github.com/noPerfection/protocol/client"
	"github.com/noPerfection/service"
	"github.com/noPerfection/service/handlers"
)

func main() {
	// c, err := service.NewClient()
	// if err != nil {
	// 	panic(err)
	// }
	// defer c.Close()

	// request := service.RequestMsg("hello", map[string]any{"name": "Jonny Dough"})
	// reply, err := c.Request(request)
	// if err != nil {
	// 	panic(err)
	// }
	// if !reply.IsOK() {
	// 	panic(reply.ErrorMessage())
	// }

	// message, err := reply.ReplyParameters().StringValue("message")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(message)
	// fmt.Println("The second name")
	// request = service.RequestMsg("hello", map[string]any{"name": "Alice Bubbleteamon"})
	// reply, err = c.Request(request)
	// if err != nil {
	// 	panic(err)
	// }
	// if !reply.IsOK() {
	// 	panic(reply.ErrorMessage())
	// }

	// message, err = reply.ReplyParameters().StringValue("message")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(message)

	// Trying with the Replier
	replierClient, err := client.NewReplier(handlers.DefaultHandlerEndpoint.Id, handlers.DefaultHandlerEndpoint.Port)
	if err != nil {
		panic(err)
	}
	request := service.RequestMsg("hello", map[string]any{"name": "Charlz de Goellault"})
	if err := replierClient.Send(request); err != nil {
		panic(err)
	}
	replied := <-replierClient.Receive()
	if !replied.IsOK() {
		panic(replied.ErrorMessage())
	}

	message, err := replied.ReplyParameters().StringValue("message")
	if err != nil {
		panic(err)
	}
	fmt.Println(message)

}
