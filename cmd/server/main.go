package main

import (
	"context"
	"fmt"
	"net/http"

	"connectrpc.com/connect"

	greetv1 "connectrpc-learning/gen/greet/v1"
	"connectrpc-learning/gen/greet/v1/greetv1connect"
)

type GreetServer struct{}

func (s *GreetServer) Greet(
	ctx context.Context,
	req *connect.Request[greetv1.GreetRequest],
) (*connect.Response[greetv1.GreetResponse], error) {

	res := connect.NewResponse(&greetv1.GreetResponse{
		Greeting: fmt.Sprintf("Hello, %s!", req.Msg.Name),
	})

	return res, nil
}

func main() {

	mux := http.NewServeMux()

	path, handler := greetv1connect.NewGreetServiceHandler(&GreetServer{})

	mux.Handle(path, handler)

	fmt.Println("Server is running on http://localhost:8080")

	http.ListenAndServe(":8080", mux)
}