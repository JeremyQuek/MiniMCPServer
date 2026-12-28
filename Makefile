run:
	TAVILY_API_KEY=$$(cat ./env/tavily.txt) go run main.go tools.go server.go 