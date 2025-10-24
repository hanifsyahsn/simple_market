Docker Compose
- make postgres: to create postgre container
- make start_db: to start the container
- make migrate_up: to migrate the schemas
- make generate: generate sqlc
- make mock: generate mock for testing
- make run: to run the service

Endpoints
- Create order 
  - curl --request POST \
    --url http://localhost:8080/orders \
    --header 'Content-Type: application/json' \
    --header 'User-Agent: insomnia/11.6.2' \
    --data '{
    "product_id": 1,
    "quantity": 10,
    "buyer_id": 1
    }'
- Get order
  - curl --request GET \
    --url http://localhost:8080/orders/1 \
    --header 'User-Agent: insomnia/11.6.2'
- Create job
  - curl --request POST \
    --url http://localhost:8080/jobs/settlement \
    --header 'Content-Type: application/json' \
    --header 'User-Agent: insomnia/11.6.2' \
    --data '{
    "from": "2025-10-07",
    "to": "2025-10-12"
    }'
- Get Job
  - curl --request GET \
    --url http://localhost:8080/jobs/job_7709202298168132425 \
    --header 'User-Agent: insomnia/11.6.2'
- Cancel Job
  - curl --request PATCH \
    --url http://localhost:8080/jobs/job_7709202298168132425 \
    --header 'User-Agent: insomnia/11.6.2'