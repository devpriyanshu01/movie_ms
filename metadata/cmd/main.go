package main

import (
	"log"
	"net"

	"movieapp/gen"
	"movieapp/metadata/internal/controller/metadata"
	grpcHandler "movieapp/metadata/internal/handler/grpc"
	"movieapp/metadata/internal/repository/memory"

	"google.golang.org/grpc"
)

/*
func main() {
	log.Println("Starting the metadata service")
	repo := memory.New()
	ctrl := metadata.New(repo)
	h := httphandler.New(ctrl)
	http.Handle("/metadata", http.HandlerFunc(h.GetMetadata))
	if err := http.ListenAndServe(":8081", nil); err != nil {
		panic(err)
	}
}
*/

func main() {
	log.Println("Starting the movie metadata service...")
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
