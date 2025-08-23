package client

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gitlab.testiny.ir/mirror-map/backend/grpc/security"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	tls                bool
	caFile             string
	serverHostOverride string
)

func init() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading grpc client .env file")
	}

	serverHostOverride = os.Getenv("GRPC_HOST")

	if serverHostOverride == "" {
		serverHostOverride = "x.test.example.com"
	}

	caFile = os.Getenv("GRPC_CA_FILE")
	if caFile == "" {
		caFile = security.Path("x509/ca_cert.pem")
	}

	tls = os.Getenv("GRPC_TLS") == "true"

}

func Connect(serverAddr string) *grpc.ClientConn {
	var opts []grpc.DialOption
	if tls {
		creds, err := credentials.NewClientTLSFromFile(caFile, serverHostOverride)
		if err != nil {
			log.Fatalf("Failed to create TLS credentials: %v", err)
		}
		opts = append(opts, grpc.WithTransportCredentials(creds))
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	conn, err := grpc.NewClient(serverAddr, opts...)
	if err != nil {
		log.Fatalf("Failed to connect to server: %v", err)
	}
	return conn
}
