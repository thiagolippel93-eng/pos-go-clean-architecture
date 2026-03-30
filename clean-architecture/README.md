# Clean Architecture - Order Listing Challenge

Este projeto implementa uma aplicação Clean Architecture em Go com listagem de pedidos exposta através de três interfaces: REST, gRPC e GraphQL.

## Arquitetura

```
├── cmd/
│   └── main.go                 # Entry point com 3 servidores
├── internal/
│   ├── entity/
│   │   └── order.go            # Entidade Order e interface OrderRepository
│   ├── usecase/
│   │   └── list_order.go       # ListOrdersUseCase
│   ├── repository/
│   │   └── order_repository.go  # Implementação do repositório
│   ├── infra/
│   │   ├── database/
│   │   │   └── db.go           # Conexão com banco e migrations
│   │   ├── web/
│   │   │   └── handler.go      # Handler REST
│   │   └── grpc/
│   │       ├── service.go      # Serviço gRPC
│   │       └── pb/
│   │           └── order.pb.go # Tipos protobuf
│   └── graphql/
│       ├── resolver.go         # Resolver GraphQL
│       └── schema.graphql      # Schema GraphQL
├── migrations/
│   └── 001_create_orders.sql    # Migração do banco
├── docker-compose.yaml         # Orquestração Docker
├── dockerfile                  # Build da aplicação
└── api.http                    # Requisições de teste
```

## Pré-requisitos

- Docker e Docker Compose instalados

## Como Executar

### 1. Subir os containers

```bash
docker compose up
```

Este comando:
- Sobe o banco de dados PostgreSQL
- Executa as migrations automaticamente
- Sobe a aplicação Go nas portas configuradas

### 2. Aguardar inicialização

O sistema aguarda até 30 segundos pelo banco de dados estar pronto antes de iniciar a aplicação.

## Endpoints

### REST API (Porta 8000)

#### Criar Order (POST)
```bash
curl -X POST http://localhost:8000/order \
  -H "Content-Type: application/json" \
  -d '{"id": "1", "price": 100.50, "tax": 10.05, "final": 110.55}'
```

#### Listar Orders (GET)
```bash
curl http://localhost:8000/order
```

### gRPC (Porta 50051)

Use uma ferramenta como [grpcurl](https://github.com/fullstorydev/grpcurl):

```bash
# Instalar grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Listar orders (com proto file)
grpcurl -plaintext -import-path ./internal/grpc/proto -proto order.proto localhost:50051 pb.OrderService/ListOrders

# Listar services disponíveis
grpcurl -plaintext localhost:50051 list
```

Ou usando um cliente Go:

```go
conn, _ := grpc.Dial("localhost:50051", grpc.WithInsecure())
client := pb.NewOrderServiceClient(conn)
resp, _ := client.ListOrders(context.Background(), &pb.Empty{})
fmt.Println(resp.Orders)
```

### GraphQL (Porta 8080)

```bash
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ listOrders { id price tax final } }"}'
```

## Ports

| Serviço   | Porta |
|-----------|-------|
| REST API  | 8000  |
| gRPC      | 50051 |
| GraphQL   | 8080  |
| PostgreSQL| 5432  |
