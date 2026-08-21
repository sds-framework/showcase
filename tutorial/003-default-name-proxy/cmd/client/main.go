package main

import (
	"fmt"
	"time"

	"github.com/noPerfection/os/arg"
	"github.com/noPerfection/service"
)

func main() {
	params := service.NewKeyValue()
	if arg.FlagExist("name") {
		params.Set("name", arg.FlagValue("name"))
	}

	c, err := service.NewClient("localhost", 8001, service.SyncReplierType)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	c.Timeout(time.Second * 3)
	c.Attempt(1)

	fmt.Printf("requesting 'hello', timeout 3s\n")
	reply, err := c.Request(&service.Request{
		Command:    "hello",
		Parameters: params,
	})
	fmt.Printf("replied successfully? %v\n", err == nil)
	if err != nil {
		panic(err)
	}
	if !reply.IsOK() {
		panic(reply.ErrorMessage())
	}

	msg, err := reply.ReplyParameters().StringValue("message")
	if err != nil {
		panic(err)
	}
	fmt.Println(msg)
}
