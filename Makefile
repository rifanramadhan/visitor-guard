.PHONY: dev-api dev-web seed build test

web/dist/.gitkeep:
	mkdir -p web/dist
	touch $@

dev-api: web/dist/.gitkeep
	VG_DEV=1 go run ./cmd/api

dev-web:
	cd web && npm run dev

seed:
	go run ./cmd/seed

build:
	cd web && npm ci && npm run build
	go build -o bin/visitor-guard ./cmd/api

test: web/dist/.gitkeep
	go vet ./...
	go test ./...
	cd web && npm test
