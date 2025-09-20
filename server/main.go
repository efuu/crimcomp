package main

import (
	"context"
	"log"
	"net/http"
	"sync/atomic"

	pb "crimson/generated/go/proto"
	"crimson/generated/go/proto/counterv1connect"

	"connectrpc.com/connect"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

type server struct {
	count atomic.Int64
}

func (s *server) IncrementCounter(ctx context.Context, req *connect.Request[pb.IncrementCounterRequest]) (*connect.Response[pb.IncrementCounterResponse], error) {
	val := s.count.Add(1)
	return connect.NewResponse(&pb.IncrementCounterResponse{Value: val}), nil
}

func (s *server) GetCounter(ctx context.Context, req *connect.Request[pb.GetCounterRequest]) (*connect.Response[pb.GetCounterResponse], error) {
	val := s.count.Load()
	return connect.NewResponse(&pb.GetCounterResponse{Value: val}), nil
}

func main() {
	mux := http.NewServeMux()
	srv := &server{}
	
	path, handler := counterv1connect.NewCounterServiceHandler(srv)
	mux.Handle(path, handler)

	log.Println("server starting on :8080")
	err := http.ListenAndServe(":8080", h2c.NewHandler(mux, &http2.Server{}))
	if err != nil {
		log.Fatal(err)
	}
}
