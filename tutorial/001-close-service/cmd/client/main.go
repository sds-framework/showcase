package main

import (
	"fmt"
	"os"
	"time"

	"github.com/noPerfection/os/arg"
	"github.com/noPerfection/os/env"
	"github.com/noPerfection/service"
	"github.com/noPerfection/service/manager"
)

func main() {
	if arg.FlagExist("close") {
		closeService()
		return
	} else if arg.FlagExist("generate") {
		pub, priv, err := service.GenerateCurveKey()
		if err != nil {
			panic(err)
		}
		fmt.Println("curve public key:", pub)
		fmt.Println("curve private key:", priv)
		return
	}

	callHello()
}

func callHello() {
	c, err := service.NewClient()
	if err != nil {
		panic(err)
	}
	defer c.Close()

	c.Timeout(time.Second)
	c.Attempt(1)

	request := service.RequestMsg("hello", map[string]any{"name": "Jonny Dough"})
	reply, err := c.Request(request)
	if err != nil {
		panic(err)
	}
	if !reply.IsOK() {
		panic(reply.ErrorMessage())
	}

	message, err := reply.ReplyParameters().StringValue("message")
	if err != nil {
		panic(err)
	}
	fmt.Println(message)
}

func closeService() {
	if err := env.LoadAnyEnv(); err != nil {
		panic(err)
	}

	c, err := service.NewClient("localhost", 8001, service.ReplierType)
	if err != nil {
		panic(err)
	}
	defer c.Close()

	c.Timeout(time.Second)
	c.Attempt(1)

	c.Allow(os.Getenv("TUTORIAL_PUBLIC_KEY"))

	request := service.RequestMsg(manager.StopService, map[string]any{"service": "main"})
	if err := c.Send(request); err != nil {
		panic(err)
	}

	fmt.Println("close signal sent")
}
