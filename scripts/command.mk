.PHONY: up
up:
	docker-compose up -d

.PHONY: down
down:
	docker-compose down

.PHONY: test
test:
	cd quiz-service && go test -cover ./...
	cd match-service && go test -cover ./...