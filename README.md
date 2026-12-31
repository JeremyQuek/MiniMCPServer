# MiniMCPServer

A small [Model Context Protocol](https://modelcontextprotocol.io) server written in Go with no dependencies outside the standard library. It gives local models (for example in LM Studio) web search, Wikipedia, the time, and read-only access to files.

It implements MCP spec version [**2025-11-25**](https://modelcontextprotocol.io/specification/2025-11-25) over HTTP. JSON-RPC 2.0 requests go by POST to `/mcp`. It does not stream.

## Tools
 
| Tool | What the model can do with it | Needs |
|---|---|---|
| `search_internet` | Search the web and get up to 10 results | Tavily key |
| `extract_url` | Read one or more web pages as markdown | Tavily key |
| `search_wikipedia` | Search English Wikipedia, or read an article by its exact title | nothing |
| `get_weather` | Get an hourly forecast for Singapore, up to 16 days ahead | nothing |
| `get_time_now` | Get the current time in any IANA timezone | nothing |
| `calculator` | Work out arithmetic, algebra and calculus exactly with SymPy | Python and SymPy |
| `read_file` | Run a read-only program such as `ls`, `cat` or `rg` | sandbox |
| `edit_file` | Replace text in an existing file | sandbox |
| `write_file` | Create a file, or overwrite an existing one | sandbox |
| `bash` | Run any bash command, for up to 60 seconds | sandbox |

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
   make setup //requires Python3.14 version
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
