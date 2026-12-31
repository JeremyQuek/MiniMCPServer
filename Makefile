.PHONY: run handler

setup:
	$$(cat ./env/python3.14.txt) -m venv .venv
	.venv/bin/pip install sympy
	echo "$(CURDIR)/.venv/bin/python3" > env/venv_python3.14.txt

run: handler
	HANDLER="$(CURDIR)/bin/handler" \
	SANDBOX="$$(cat ./env/sandbox.txt)" \
	TAVILY_API_KEY="$$(cat ./env/tavily.txt)" \
	PYTHON3="$$(cat ./env/venv_python3.14.txt)" \
	go run main.go tools.go server.go

handler:
	go build -o ./bin/handler ./helpers/handler.go