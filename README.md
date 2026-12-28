# MiniMCPServer

A small [Model Context Protocol](https://modelcontextprotocol.io) server written in Go with no dependencies outside the standard library. It gives local models (for example in LM Studio) web search, Wikipedia, the time, and read-only access to files.

It implements MCP spec version [**2025-11-25**](https://modelcontextprotocol.io/specification/2025-11-25) over HTTP. JSON-RPC 2.0 requests go by POST to `/mcp`. It does not stream.

## Tools

| Tool | What it does | Needs |
|---|---|---|
| `search` | Web search, up to 10 results | Tavily key |
| `extract` | Fetches one or more URLs and returns them as markdown | Tavily key |
| `wikipedia` | Searches English Wikipedia, or fetches an article by exact title (`introOnly` returns just the intro) | nothing |
| `time_now` | Current local time (Singapore, UTC+8) | nothing |
| `read_command` | Runs one read-only program from an allow-list, from `/Users` | nothing |

### `read_command`

The program name goes in `command`. Every flag and path goes in `args`:

```json
{"command": "ls", "args": ["-la", "datou"]}
```

Allowed programs: `ls pwd du df cat head tail nl wc cut rg stat diff cmp jq strings shasum basename dirname realpath uname which`.

Flags that would make an allowed program run another program are blocked (`rg --pre`, `rg --hostname-bin`). The tool does not restrict paths, so it can read any file your user account can read.

## Running

1. Put your [Tavily](https://tavily.com) API key in `env/tavily.txt`. The `env/` folder is in `.gitignore`.
2. Start the server:

   ```sh
   make run
   ```

   It listens on `http://localhost:8080/mcp`. For debug logging, which includes each request body, set `LOG_LEVEL=debug`.

3. Add it to your MCP client:

   ```json
   {
     "mcpServers": {
       "mini": { "url": "http://localhost:8080/mcp" }
     }
   }
   ```

## Implemented methods

- `initialize`
- `notifications/initialized`
- `tools/list`
- `tools/call`

Anything else returns `-32601 method not found`.

## Layout

```
main.go        entry point, logging setup
server.go      HTTP handler, JSON-RPC dispatch, tools/call routing
tools.go       tool implementations (Tavily, Wikipedia, time, read_command)
mcp/           protocol types, constants, tool schemas
```

## References

- [MCP specification (2025-11-25)](https://modelcontextprotocol.io/specification/2025-11-25)
- [MCP docs](https://modelcontextprotocol.io)
- [JSON-RPC 2.0](https://www.jsonrpc.org/specification)
