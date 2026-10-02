run:
	go run ./cmd/main.go
build:
	swag init -g main.go --dir ./cmd,./internal --output docs --parseDependency --parseInternal
	go build -o app.exe ./cmd/main.go
