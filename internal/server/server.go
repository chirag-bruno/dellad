package server

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/afero"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	v1 "github.com/chirag-bruno/dellad/gen/proto/v1"
	"github.com/chirag-bruno/dellad/internal/service/brucollection"
	"github.com/chirag-bruno/dellad/internal/service/collections"
	"github.com/chirag-bruno/dellad/internal/service/events"
	"github.com/chirag-bruno/dellad/internal/service/mockserver"
	"github.com/chirag-bruno/dellad/internal/service/opencollection"
	"github.com/chirag-bruno/dellad/internal/service/root"
	"github.com/chirag-bruno/dellad/internal/service/scenarios"
)

// Server represents the gRPC server
type Server struct {
	grpcServer *grpc.Server
	port       int
	db         *bbolt.DB
	fs         afero.Fs
}

// New creates a new gRPC server with dependencies
func New(port int, db *bbolt.DB, fs afero.Fs) *Server {
	grpcServer := grpc.NewServer()

	// Register all services with dependencies
	v1.RegisterRootServiceServer(grpcServer, root.New(db, fs))
	v1.RegisterOpenCollectionServiceServer(grpcServer, opencollection.New(db, fs))
	v1.RegisterBruCollectionServiceServer(grpcServer, brucollection.New(db, fs))
	v1.RegisterCollectionsServiceServer(grpcServer, collections.New(db, fs))
	v1.RegisterScenariosServiceServer(grpcServer, scenarios.New(db, fs))
	v1.RegisterMockServerServiceServer(grpcServer, mockserver.New(db, fs))
	v1.RegisterEventsServiceServer(grpcServer, events.New(db, fs))

	// Enable gRPC reflection for tools like grpcurl
	reflection.Register(grpcServer)

	return &Server{
		grpcServer: grpcServer,
		port:       port,
		db:         db,
		fs:         fs,
	}
}

// Start starts the gRPC server
func (s *Server) Start() error {
	// Create a listener
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	// Setup graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down server...")
		s.grpcServer.GracefulStop()
		if s.db != nil {
			if err := s.db.Close(); err != nil {
				log.Printf("Error closing database: %v", err)
			}
		}
	}()

	log.Printf("Server listening on port %d", s.port)
	if err := s.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}

// Stop gracefully stops the server
func (s *Server) Stop() {
	s.grpcServer.GracefulStop()
	if s.db != nil {
		if err := s.db.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}
}
