package main

import (
	"log"
	"net"

	productpb "github.com/e-commerce-microservice/product-service/gen"
	cfg "github.com/e-commerce-microservice/product-service/internals/config"
	"github.com/e-commerce-microservice/product-service/internals/db"
	"github.com/e-commerce-microservice/product-service/internals/repo"
	"github.com/e-commerce-microservice/product-service/internals/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	config, err := cfg.NewConfig()
	if err != nil {
		log.Fatalf("cannot load config: %v", err)
	}

	mongoClient, err := db.NewMongoClient(config)
	if err != nil {
		log.Fatalf("cannot connect to mongodb: %v", err)
	}

	productRepo := repo.NewProductRepo(mongoClient)
	productService := service.NewProductService(productRepo)

	lis, err := net.Listen("tcp", config.Port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	productpb.RegisterProductServiceServer(s, productService)
	reflection.Register(s)

	log.Printf("Product server listening on %s", config.Port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
