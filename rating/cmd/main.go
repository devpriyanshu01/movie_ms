package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	"movieapp/gen"
	"movieapp/pkg/discovery"
	"movieapp/pkg/discovery/consul"
	"movieapp/rating/internal/controller/rating"

	// "movieapp/rating/internal/handler/grpc"
	grpcHandler "movieapp/rating/internal/handler/grpc"
	// httpHandler "movieapp/rating/internal/handler/http"
	"movieapp/rating/internal/repository/memory"

	"google.golang.org/grpc"
)

// func main() {
// 	log.Println("Starting the rating service")
// 	repo := memory.New()
// 	ctrl := rating.New(repo)
// 	h := httphandler.New(ctrl)
// 	http.Handle("/rating", http.HandlerFunc(h.Handle))
// 	if err := http.ListenAndServe(":8082", nil); err != nil {
// 		panic(err)
// 	}
// }
//

const serviceName = "rating"

func main() {
	var port int
	flag.IntVar(&port, "port", 8082, "API handler port")
	flag.Parse()
	log.Printf("Starting the rating service on port %d", port)
	registry, err := consul.NewRegistry("localhost:8500")
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	instanceID := discovery.GenerateInstanceID(serviceName)
	if err := registry.Register(ctx, instanceID, serviceName, fmt.Sprintf("localhost:%d", port)); err != nil {
		panic(err)
	}
	go func() {
		for {
			if err := registry.ReportHealthyState(instanceID, serviceName); err != nil {
				log.Println("Failed to report healthy state: " + err.Error())
			}
			time.Sleep(1 * time.Second)
		}
	}()
	defer registry.Deregister(ctx, instanceID, serviceName)
	repo := memory.New()
	ctrl := rating.New(repo)
	// h := httpHandler.New(ctrl)
	// http.Handle("/rating", http.HandlerFunc(h.Handle))
	// if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
	// panic(err)
	// }
	h := grpcHandler.New(ctrl)
	lis, err := net.Listen("tcp", "localhost:8082")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	srv := grpc.NewServer()

	gen.RegisterRatingServiceServer(srv, h)
	if err := srv.Serve(lis); err != nil {
		panic(err)
	}
}
