package main


import (
	"net/http"
	"log/slog"
	"os"
	"mcpserver/mcp"
	"time"
	"io"
	"encoding/json"
	"strconv"
)


type MCPServer struct {
	addr string
	tools []*func() ([]byte, error)
	srv *http.Server
}

func NewMCPServer(addr string, tools []*func() ([]byte, error)) (*MCPServer) {
	return &MCPServer{
		srv:&http.Server {Addr: addr,},
		addr:addr,
		tools:tools,
	}
}
var tools = []mcp.Tool{ 
	mcp.TimeNowTool, 
	mcp.GetWeatherTool,
	mcp.SearchTool,
	mcp.ExtractTool, 
	mcp.WikipediaTool, 
	mcp.ReadFileTool,
	mcp.CreateFileTool,
	mcp.EditFileTool,
	mcp.AppendFileTool,
	mcp.BashTool,
}


func executeToolCall(req *mcp.MCPRequest, resp *mcp.MCPResponse, attrs []any) {
	var tool_call mcp.MCPToolCall
	json.Unmarshal(req.Params, &tool_call)
	attrs = append(attrs, "tool", tool_call.Name)
	var res []byte
	var err error

	switch tool_call.Name {
		case "search_internet":
			query, ok := tool_call.Args["query"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "query must be a string"}
				break
			}
			attrs = append(attrs, "query", query)
			res, err = searchTavily(query)

		case "extract_url":
			raw, ok := tool_call.Args["urls"].([]any)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "urls must be an array of strings"}
				break
			}
			var urls []string
			for _, u := range raw {
				if s, ok := u.(string); ok {
					urls = append(urls, s)
				}
			}
			attrs = append(attrs, "urls", len(urls))
			res, err = extractTavily(urls)
			
		case "get_time_now":
			location,ok := tool_call.Args["location"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "location must be a string"}
				break
			}
			res,err = getTimeNow(location)
			attrs = append(attrs, "location", location)

		case "search_wikipedia":
			search, ok := tool_call.Args["search"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "location must be a string"}
				break
			}
			title, ok := tool_call.Args["title"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "location must be a string"}
				break
			}
			introOnly, ok := tool_call.Args["introOnly"].(bool)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "location must be a bool"}
				break
			}

			attrs = append(attrs, "search", search)
			attrs = append(attrs, "title", title)
			attrs = append(attrs, "introOnly", introOnly)
			
			res, err = searchWikipedia(search, title, introOnly)

		case "get_weather":
			var days int
			switch d := tool_call.Args["forecast_days"].(type) {
			case float64:
				days = int(d)
			case string:
				days, _ = strconv.Atoi(d)
			}
			if days < 1 || days > 16 {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "forecast_days must be an integer from 1 to 16"}
				break
			}
			raw, ok := tool_call.Args["hourly"].([]any)
			if !ok || len(raw) == 0 {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "hourly must be a non-empty array of strings"}
				break
			}
			allowed := map[string]bool{
				"temperature_2m": true, "relative_humidity_2m": true,
				"precipitation_probability": true, "rain": true, "showers": true,
			}
			hourly := map[string]bool{}
			for _, h := range raw {
				s, _ := h.(string)
				if !allowed[s] {
					resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "unsupported hourly variable: " + s}
					break
				}
				hourly[s] = true
			}
			if resp.Error != nil {
				break
			}
			attrs = append(attrs, "days", days, "hourly", raw)
			res, err = getWeather(days, hourly)

		case "read_file":
			command, ok := tool_call.Args["command"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "command must be a string"}
				break
			}
			raw, _ := tool_call.Args["args"].([]any)
			var args []string
			for _, a := range raw {
				if s, ok := a.(string); ok {
					args = append(args, s)
				}
			}
			attrs = append(attrs, "command", command, "args", args)
			res, err = readFile(command, args)

		case "create_file":
			command, ok := tool_call.Args["command"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "command must be a string"}
				break
			}
			raw, _ := tool_call.Args["args"].([]any)
			var args []string
			for _, a := range raw {
				if s, ok := a.(string); ok {
					args = append(args, s)
				}
			}
			attrs = append(attrs, "command", command, "args", args)
			res, err = createFile(command, args)

		case "edit_file":
			path, ok := tool_call.Args["path"].(string)
			if !ok || path == "" {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "path must be a non-empty string"}
				break
			}
			oldString, ok := tool_call.Args["old_string"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "old_string must be a string"}
				break
			}
			newString, ok := tool_call.Args["new_string"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "new_string must be a string"}
				break
			}
			replaceAll, _ := tool_call.Args["replace_all"].(bool) 

			attrs = append(attrs, "path", path, "replace_all", replaceAll)
			res, err = editFile(path, []byte(oldString), []byte(newString), replaceAll)
		
		case "append_file":
			path, ok := tool_call.Args["path"].(string)
			if !ok || path == "" {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "path must be a non-empty string"}
				break
			}
			content, ok := tool_call.Args["content"].(string)
			if !ok {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "content must be a string"}
				break
			}
			attrs = append(attrs, "path", path, "bytes", len(content))
			res, err = appendFile(path, []byte(content))

		case "bash":
			command, ok := tool_call.Args["command"].(string)
			if !ok || command == "" {
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "command must be a non-empty string"}
				break
			}
			attrs = append(attrs, "command", command)
			res, err = runBash(command)
		default:
				resp.Error = &mcp.ErrorMap{Code: mcp.InvalidParams, Message: "unknown tool: " + tool_call.Name}
				return
		}
	if resp.Error != nil {
		return
	}
	if err != nil {
		resp.Error = &mcp.ErrorMap{Code: mcp.InternalError, Message: tool_call.Name + " failed: " + err.Error()}
		return 
	}
	resp.Result =mcp.ResultMap{"content": []map[string]any{
							{"type": "text", "text": string(res)},
							}}
}


func handleMCP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	if r.Method != http.MethodPost {
		slog.Debug("rejected non-POST request", "method", r.Method, "remote", r.RemoteAddr)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	buf, err := io.ReadAll(r.Body)
	if (err!=nil) {
		slog.Error("read request body", "err", err)
		resp := mcp.NewMCPResponse("-1")
		resp.Error = &mcp.ErrorMap{Code:mcp.InternalError}
		buf,_ = json.Marshal((resp))
		w.Write(buf)
		return;
	}

	var req mcp.MCPRequest
	if err := json.Unmarshal(buf, &req); err != nil {
		slog.Warn("invalid JSON body", "err", err)
		resp := mcp.NewMCPResponse(nil)
		resp.Error = &mcp.ErrorMap{Code: mcp.ParseError, Message: "parse error: " + err.Error()}
		buf, _ = json.Marshal(resp)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(buf)
		return
	}
	slog.Debug("request body", "body", string(buf))

	// Notifications (e.g. notifications/initialized) have no id and get no reply body.
	if req.Id == nil {
		slog.Debug("notification", "method", req.Method)
		w.WriteHeader(http.StatusAccepted)
		return
	}

	attrs := []any{"method", req.Method, "id", req.Id}
	resp := mcp.NewMCPResponse(req.Id)
	switch req.Method {
		case mcp.Initialize:
			var initParams mcp.InitializeParams
			err = json.Unmarshal(req.Params, &initParams)
			if err!= nil {slog.Info("initialize", "client_version", initParams.ProtocolVersion)}
			resp.Result = mcp.InitResponse

		case mcp.ToolList:
			resp.Result = mcp.ResultMap{"tools": tools}
		case mcp.ToolCall:
			executeToolCall(&req, resp, attrs)

		default:
			resp.Error = &mcp.ErrorMap{Code: mcp.MethodNotFound, Message: "method not found: " + req.Method}
	}

	buf, _ = json.Marshal(resp)
	w.Header().Set("Content-Type", "application/json")
	w.Write(buf)

	attrs = append(attrs, "duration", time.Since(start).Round(time.Millisecond))
	if resp.Error != nil {
		slog.Warn("mcp request failed", append(attrs, "code", resp.Error.Code, "error", resp.Error.Message)...)
	} else {
		slog.Info("mcp request", attrs...)
	}
}

func (mcp *MCPServer) Start() {
	http.HandleFunc("/mcp", handleMCP)
	if err := mcp.srv.ListenAndServe(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}