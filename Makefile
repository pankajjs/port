build:
	go build -o ./port main.go

run: build
	@./port
