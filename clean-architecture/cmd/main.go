package main

import (
	grpcserver "clean-architecture/internal/grpc"
	"clean-architecture/internal/grpc/pb"
	"clean-architecture/internal/infra/database"
	"clean-architecture/internal/infra/web"
	"clean-architecture/internal/repository"
	"clean-architecture/internal/usecase"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/graphql-go/graphql"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Conexão com DB com retry
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		dbPassword = "postgres"
	}
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "orders"
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	var db *database.DB
	var err error

	// Retry da conexão com DB por até 30 segundos
	for i := 0; i < 30; i++ {
		db, err = database.NewDB(dsn)
		if err == nil {
			break
		}
		log.Printf("Falha ao se conectar com o banco de dados, nova tentativa em 1 segundo... (%d/30)", i+1)
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		log.Fatalf("Falha ao se conectar com o banco de dados: %v", err)
	}
	defer db.Close()

	log.Println("Executando migrations...")
	if err := db.RunMigrations(); err != nil {
		log.Fatalf("Falha ao executar migrations: %v", err)
	}
	log.Println("Migrations executadas com sucesso")

	// Initialização repository
	orderRepo := repository.NewOrderRepository(db.DB)

	// Initialização use case
	listOrdersUseCase := usecase.NewListOrdersUseCase(orderRepo)

	httpErr := make(chan error, 1)
	grpcErr := make(chan error, 1)
	graphqlErr := make(chan error, 1)

	// Start gRPC server
	go func() {
		grpcPort := os.Getenv("GRPC_PORT")
		if grpcPort == "" {
			grpcPort = "50051"
		}
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			grpcErr <- err
			return
		}
		s := grpc.NewServer()
		grpcSvc := grpcserver.NewOrderService(listOrdersUseCase)
		pb.RegisterOrderServiceServer(s, grpcSvc)
		// Register reflection service for grpcurl
		reflection.Register(s)
		log.Printf("gRPC server listening on port %s", grpcPort)
		grpcErr <- s.Serve(lis)
	}()

	// Start GraphQL server
	go func() {
		graphqlPort := os.Getenv("GRAPHQL_PORT")
		if graphqlPort == "" {
			graphqlPort = "8080"
		}

		// Define GraphQL schema
		orderType := graphql.NewObject(graphql.ObjectConfig{
			Name: "Order",
			Fields: graphql.Fields{
				"id":    &graphql.Field{Type: graphql.ID},
				"price": &graphql.Field{Type: graphql.Float},
				"tax":   &graphql.Field{Type: graphql.Float},
				"final": &graphql.Field{Type: graphql.Float},
			},
		})

		queryType := graphql.NewObject(graphql.ObjectConfig{
			Name: "Query",
			Fields: graphql.Fields{
				"listOrders": &graphql.Field{
					Type: graphql.NewList(orderType),
					Resolve: func(p graphql.ResolveParams) (interface{}, error) {
						return graphqlResolver(listOrdersUseCase)
					},
				},
			},
		})

		schema, _ := graphql.NewSchema(graphql.SchemaConfig{
			Query: queryType,
		})

		http.Handle("/graphql", &graphqlHandler{schema: schema})

		log.Printf("GraphQL server listening on port %s", graphqlPort)
		graphqlErr <- http.ListenAndServe(":"+graphqlPort, nil)
	}()

	// Start REST server
	go func() {
		handler := &web.WebHandler{
			ListOrders: listOrdersUseCase,
			Repository: orderRepo,
		}
		restPort := os.Getenv("REST_PORT")
		if restPort == "" {
			restPort = "8000"
		}
		http.HandleFunc("/order", handler.ListOrdersHandler)
		log.Printf("REST server listening on port %s", restPort)
		httpErr <- http.ListenAndServe(":"+restPort, nil)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-quit:
		log.Println("Shutting down servers...")
	case err := <-httpErr:
		log.Printf("REST server error: %v", err)
	case err := <-grpcErr:
		log.Printf("gRPC server error: %v", err)
	case err := <-graphqlErr:
		log.Printf("GraphQL server error: %v", err)
	}
}

func graphqlResolver(useCase *usecase.ListOrdersUseCase) ([]map[string]interface{}, error) {
	orders, err := useCase.Execute()
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, o := range orders {
		result = append(result, map[string]interface{}{
			"id":    o.ID,
			"price": o.Price,
			"tax":   o.Tax,
			"final": o.Final,
		})
	}
	return result, nil
}

type graphqlHandler struct {
	schema graphql.Schema
}

func (h *graphqlHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result := graphql.Do(graphql.Params{
		Schema:        h.schema,
		RequestString: req.Query,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
