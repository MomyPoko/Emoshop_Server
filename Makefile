genproto:
	protoc --proto_path=proto \
		--go_out=pkg/pb --go_opt=paths=source_relative \
		--go-grpc_out=pkg/pb --go-grpc_opt=paths=source_relative \
		--grpc-gateway_out=pkg/pb --grpc-gateway_opt=paths=source_relative \
		proto/*.proto


userdb:
	docker run --name emoshop-userdb \
	    -e POSTGRES_USER=postgres \
	    -e POSTGRES_PASSWORD=secretpass \
	    -e POSTGRES_DB=userdb \
	    -p 5432:5432 \
	    -d postgres:15-alpine

pcodb:
	docker run --name emoshop-productcartorderdb \
	    -e POSTGRES_USER=postgres \
	    -e POSTGRES_PASSWORD=secretpass \
	    -e POSTGRES_DB=productcartorderdb \
	    -p 5433:5432 \
	    -d postgres:15-alpine

activitydb:
	docker run --name emoshop-activitylog \
	    -p 27017:27017 \
	    -d mongo:6.0-jammy

backgrounddb:
	docker run --name emoshop-backgroundredis \
	    -p 6379:6379 \
	    -d redis:7-alpine

pgadmin:
	docker run --name emoshopdb \
	    -p 80:80 \
	    -e PGADMIN_DEFAULT_EMAIL=user@domain.com \
	    -e PGADMIN_DEFAULT_PASSWORD=pgsecretpass \
	    -d dpage/pgadmin4

mongosh:
	docker exec -it emoshop-activitylog mongosh

compose:
	docker compose up -d

compose-build:
	docker compose up --build

# export K8S_NAME=emoshop-cluster
# export K8S_ZONE=asia-southeast1-b
# export PROJECT_ID=carbide-acre-467704-s3
  
#  protoc -I=proto \
#   --go_out=pkg \
#   --go-grpc_out=pkg \
#   --grpc-gateway_out=pkg \
#   --go_opt=paths=source_relative \
#   --go-grpc_opt=paths=source_relative \
#   --grpc-gateway_opt=paths=source_relative \
#   proto/*.proto
# docker start emoshop-userdb emoshop-productcartorderdb emoshop-activitylog emoshop-backgroundredis emoshopdb