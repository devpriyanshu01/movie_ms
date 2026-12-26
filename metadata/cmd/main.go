package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	grpcHandler "movieapp/metadata/internal/handler/grpc"
	"movieapp/gen"
	"movieapp/metadata/internal/controller/metadata"
	"movieapp/metadata/internal/repository/memory"
	"movieapp/pkg/discovery"
	"movieapp/pkg/discovery/consul"

	"google.golang.org/grpc"
)

//	func main() {
//		log.Println("Starting the metadata service")
//		repo := memory.New()
//		ctrl := metadata.New(repo)
//		h := httphandler.New(ctrl)
//		http.Handle("/metadata", http.HandlerFunc(h.GetMetadata))
//		if err := http.ListenAndServe(":8081", nil); err != nil {
//			panic(err)
//		}
//	}

const serviceName = "metadata"

func main() {
	var port int
	flag.IntVar(&port, "port", 8081, "API handler port")
	flag.Parse()
	log.Printf("Starting metadata service on port %d\n", port)
	registry, err := consul.NewRegistry("localhost:8500")
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	instanceID := discovery.GenerateInstanceID(serviceName)

	err = registry.Register(ctx, instanceID, serviceName, fmt.Sprintf("localhost:%d", port))
	if err != nil {
		panic(err)
	}

	go func() {
		if err := registry.ReportHealthyState(instanceID, serviceName); err != nil {
			log.Println("Failed to report healthy state: " + err.Error())
		}
		time.Sleep(1 * time.Second)
	}()
	defer registry.Deregister(ctx, instanceID, serviceName)

	//below were previously present.

	// log.Println("Starting the movie metadata service...")
	repo := memory.New()
	svc := metadata.New(repo)
	h := grpcHandler.New(svc)

	lis, err := net.Listen("tcp", "localhost:8081")
	if err != nil {
		log.Fatalf("failed to listen: %v\n", err)
	}

	srv := grpc.NewServer()
	gen.RegisterMetadataServiceServer(srv, h)

	if err := srv.Serve(lis); err != nil {
		panic(err)
	}
}
