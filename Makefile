.PHONY: run handler

run: handler
	HANDLER="$(CURDIR)/bin/handler" \
	SANDBOX="$$(cat ./env/sandbox.txt)" \
	TAVILY_API_KEY="$$(cat ./env/tavily.txt)" \
	go run main.go tools.go server.go

handler:
	go build -o ./bin/handler ./sandbox/write_handler.go