gen:
	protoc --go_out=./api/grpc --go-grpc_out=./api/grpc --proto_path=./api/grpc/proto ./api/grpc/proto/*.proto
start:
	go run ./cmd/main.go
show:	
	curl -X GET "localhost:9200/_cat/indices?v"