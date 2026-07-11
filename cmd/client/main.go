package main

import (
	"context"
	"log"
	"net/http"

	"connectrpc.com/connect"

	greetv1 "connectrpc-learning/gen/greet/v1"
	"connectrpc-learning/gen/greet/v1/greetv1connect"
)

func main() {

	client := greetv1connect.NewGreetServiceClient(
		http.DefaultClient,
		"http://localhost:8080",
	)

	req := connect.NewRequest(&greetv1.GreetRequest{
		Name: "Muskan",
	})

	res, err := client.Greet(context.Background(), req)
	if err != nil {
		log.Fatal(err)
	}

	log.Println(res.Msg.Greeting)
}