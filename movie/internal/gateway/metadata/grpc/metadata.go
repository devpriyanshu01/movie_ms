package grpc

import (
	"context"
	"movieapp/gen"
	"movieapp/internal/grpcutil"
	"movieapp/metadata/pkg/model"
	"movieapp/pkg/discovery"
)

//Gateway defines movie metadata grpc gateway.
type Gateway struct {
	registry discovery.Registry
}

//New creates a new grpc gatway for a movie metadata service.
func New(registry discovery.Registry) *Gateway {
	return &Gateway{registry}
}

//Get returns movie metadata by a movie id.
func (g *Gateway) Get(ctx context.Context, id string) (*model.Metadata, error) {
	conn, err := grpcutil.ServiceConnection(ctx, "metadata", g.registry)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	client := gen.NewMetadataServiceClient(conn)

	res, err := client.GetMetadata(ctx, &gen.GetMetadataRequest{MovieId: id})
	if err != nil {
		return nil, err
	}

	return model.MetadataFromProto(res.Metadata), nil
} 

