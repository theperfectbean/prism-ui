.PHONY: dev build up down logs clean

dev:
	docker compose up --build

build:
	docker compose build

up:
	docker compose -f docker-compose.yml up -d

down:
	docker compose down

logs:
	docker compose logs -f

clean:
	docker compose down -v
