package web

import (
	"errors"
	gRPC2 "google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"store/library/config"
)

func NewClientConn(server *config.Server) (*gRPC2.ClientConn, error) {
	if server == nil {
		return nil, errors.New("invalid server config")
	}
	var opts []gRPC2.DialOption
	if server.Cert != "" {
		creds, err := credentials.NewClientTLSFromFile(server.Cert, "")
		if err != nil {
			return nil, err
		}
		opts = append(opts, gRPC2.WithTransportCredentials(creds))
	} else {
		opts = append(opts, gRPC2.WithInsecure())
	}

	cc, err := gRPC2.Dial(server.Address, opts...)
	return cc, err
}
