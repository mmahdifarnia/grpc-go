package server

import (
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"gitlab.testiny.ir/mirror-map/backend/grpc/security"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var (
	tls      bool
	certFile string
	keyFile  string
)

func init() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading grpc server .env file")
	}

	certFile = os.Getenv("GRPC_CERT_FILE")
	if certFile == "" {
		certFile = security.Path("x509/server_cert.pem")
	}
	keyFile = os.Getenv("GRPC_KEY_FILE")
	if keyFile == "" {
		keyFile = security.Path("x509/server_key.pem")
	}

	tls = os.Getenv("GRPC_TLS") == "true"

}

func Serve(serverAddr string, lisCh chan<- net.Listener, srvCh chan<- *grpc.Server) {

	lis, err := net.Listen("tcp", serverAddr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	lisCh <- lis

	var opts []grpc.ServerOption

	if tls {
		if certFile == "" {
			certFile = security.Path("x509/server_cert.pem")
		}
		if keyFile == "" {
			keyFile = security.Path("x509/server_key.pem")
		}
		creds, err := credentials.NewServerTLSFromFile(certFile, keyFile)
		if err != nil {
			log.Fatalf("Failed to generate credentials: %v", err)
		}
		opts = []grpc.ServerOption{grpc.Creds(creds)}
	}

	srv := grpc.NewServer(opts...)

	srvCh <- srv
}
