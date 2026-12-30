package mcp

type Property struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
	Items       *Property `json:"items,omitempty"`
	Enum        []string  `json:"enum,omitempty"`
}

type InputSchema struct {
	Type       string              `json:"type"` // always "object"
	Properties map[string]Property `json:"properties"`
	Required   []string            `json:"required,omitempty"`
	
}

type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
	
}

var SearchTool = Tool{
	Name:        "search",
	Description: "Search the web with a natural language query. Returns up to 10 results.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"query": {Type: "string", Description: "What to search for"},
		},
		Required: []string{"query"},
	},
}

var ExtractTool = Tool{
	Name:        "extract",
	Description: "Fetch one or more web pages and return their content as markdown.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"urls": {
				Type:        "array",
				Description: "Full URLs of the pages to fetch",
				Items:       &Property{Type: "string"},
			},
		},
		Required: []string{"urls"},
	},
}

var TimeNowTool = Tool{
	Name:        "time_now",
	Description: "Get the local time now, location is in Singapore UTC+0800",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{},
		Required: []string{},
	},
}


var WikipediaTool = Tool{
	Name:        "wikipedia",
	Description: "Search English Wikipedia by keyword, or fetch an article as plain text by exact title. Search first if unsure of the title.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"search": {
				Type:        "string",
				Description: "keywords to find articles",
			},
			"title": {
				Type:        "string",
				Description: "exact title of the article to fetch",
			},
			"introOnly": {
				Type:        "boolean",
				Description: "return just the intro, which saves a lot of context",
			},
		},
		Required: []string{},
	},
}

var ReadCommandTool = Tool{
	Name:        "read_command",
	Description: "Run one allow-listed read-only program (ls, cat, head, tail, rg, wc, stat, diff, jq, etc.) and return its output. command is ONLY the program name; every flag and path goes in args as separate strings. Example: to run `ls -la datou`, send command \"ls\" and args [\"-la\", \"datou\"]. Never put spaces or flags in command.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"command": {Type: "string", Description: "Program name only, a single word with no spaces or flags, e.g. \"ls\". Not \"ls -la\"."},
			"args": {
				Type:        "array",
				Description: "Each flag and path as its own string, e.g. [\"-la\", \"datou\"]. Leave empty if none.",
				Items:       &Property{Type: "string"},
			},
		},
		Required: []string{"command"},
	},
}
  
var GetWeatherTool = Tool{
	Name:        "get_weather",
	Description:  "This tool returns the hourly weather forecast for Singapore only. forecast_days is 1 to 16, where 1 means today. hourly lists the variables to return: temperature_2m (°C), relative_humidity_2m (%), precipitation_probability (%), rain (mm) and showers (mm). Total rainfall is rain plus showers. Example: for rain tomorrow, send forecast_days 2 and hourly [\"precipitation_probability\", \"rain\", \"showers\"]. In the response, index i in every array matches the hour at time[i].",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"forecast_days": {
				Type: "integer", 
				Description: "Number of days of forecast, including the current day"},
			"hourly": {
				Type:        "array",
				Description: "The metrics of forecast desired, the api provides temperature, humidity, precipitation proability, rain and showers",
				Items:      &Property{
					Type: "string",
					Enum: []string{
						"temperature_2m", "relative_humidity_2m",
						"precipitation_probability", "rain", "showers",
					},
				},
			},
		},
		Required: []string{"hourly", "forecast_days"},
	},
}
  