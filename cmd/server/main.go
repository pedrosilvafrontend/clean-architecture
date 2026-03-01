package main

import (
	"database/sql"
	"log"
	"net"
	"net/http"
	"time"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"

	"github.com/pedrosilvafrontend/clean-architecture/internal/infra/database"
	graphqlInfra "github.com/pedrosilvafrontend/clean-architecture/internal/infra/graphql"
	grpcInfra "github.com/pedrosilvafrontend/clean-architecture/internal/infra/grpc"
	"github.com/pedrosilvafrontend/clean-architecture/internal/infra/grpc/pb"
	"github.com/pedrosilvafrontend/clean-architecture/internal/infra/web"
	"github.com/pedrosilvafrontend/clean-architecture/internal/usecase"
)

func main() {

	dsn := "postgres://postgres:postgres@db:5432/orders?sslmode=disable"

	var db *sql.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil && db.Ping() == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("database connection failed")
	}

	repo := database.NewOrderRepository(db)
	listUC := usecase.NewListOrdersUseCase(repo)

	// REST
	go func() {
		handler := &web.OrderHandler{
			ListOrdersUseCase: listUC,
			Repository:        repo,
		}
		http.ListenAndServe(":8000", handler.Routes())
	}()

	// gRPC
	go func() {
		lis, _ := net.Listen("tcp", ":50051")
		s := grpc.NewServer()
		pb.RegisterOrderServiceServer(s, &grpcInfra.OrderService{
			ListOrdersUseCase: listUC,
		})
		s.Serve(lis)
	}()

	// GraphQL
	schema, _ := graphqlInfra.NewSchema(listUC)
	http.Handle("/graphql", graphqlInfra.Handler(schema))
	http.ListenAndServe(":8080", nil)
}
