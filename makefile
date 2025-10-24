migrate_up:
	migrate -path db/migration -database "postgresql://postgres:12345@localhost:5432/simple_market?sslmode=disable" -verbose up

migrate_down:
	migrate -path db/migration -database "postgresql://postgres:12345@localhost:5432/simple_market?sslmode=disable" -verbose down

start_db:
	docker start simple_market

stop_db:
	docker stop simple_market

create_db:
	docker exec -it simple_market createdb -U postgres -O postgres simple_market

drop_db:
	docker exec -it simple_market dropdb -U postgres simple_market

postgres:
	docker run --name simple_market -e POSTGRES_PASSWORD=12345 -e POSTGRES_USER=postgres -e POSTGRES_DB=simple_market -p 5432:5432 -v simple_market:/var/lib/postgresql/data -d postgres:9.6

remove_db_danger:
	docker rm simple_market

remove_volume_danger:
	docker volume rm simple_market

generate:
	sqlc generate

test_coverage:
	go test -v -coverprofile=coverage.out ./...

coverage_report_view:
	go tool cover -html=coverage.out

run:
	go run main.go

mock:
	mockgen -package mockdb --destination db/mock/store.go github.com/hanifsyahsn/simple_market/db/sqlc Store

.PHONY: migrate_up, migrate_down, start_db, stop_db, create_db, drop_db, postgres, remove_db_danger, remove_volume_danger, generate, test_coverage, coverage_report_view, run, mock
