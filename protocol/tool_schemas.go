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
	Name:        "search_internet",
	Description: "Search the web. Returns up to 10 results.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"query": {Type: "string"},
		},
		Required: []string{"query"},
	},
}

var ExtractTool = Tool{
	Name:        "extract_url",
	Description: "Fetch web pages as markdown.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"urls": {
				Type:        "array",
				Description: "Full URLs",
				Items:       &Property{Type: "string"},
			},
		},
		Required: []string{"urls"},
	},
}

var TimeNowTool = Tool{
	Name:        "get_time_now",
	Description: "Get the current date and time in a timezone.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"location": {
				Type:        "string",
				Description: "IANA timezone, e.g. \"America/New_York\", or \"local\" for Singapore.",
			},
		},
		Required: []string{"location"},
	},
}

var WikipediaTool = Tool{
	Name:        "search_wikipedia",
	Description: "Search English Wikipedia, or fetch an article by exact title. Send search or title, not both. Search first if unsure of the title.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"search": {Type: "string", Description: "Keywords"},
			"title":  {Type: "string", Description: "Exact article title"},
			"introOnly": {
				Type:        "boolean",
				Description: "With title, return only the intro. Saves context.",
			},
		},
	},
}

var ReadFileTool = Tool{
	Name:        "read_file",
	Description: "Run one read-only program in the sandbox folder. No shell syntax (|, *, &&); use bash for that. Example: `ls -la notes` is command \"ls\", args [\"-la\", \"notes\"].",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"command": {
				Type:        "string",
				Description: "Program name only, no flags",
				Enum: []string{
					"ls", "pwd", "du", "df",
					"cat", "head", "tail", "nl", "wc", "cut",
					"rg",
					"stat", "diff", "cmp", "jq", "strings", "shasum",
					"basename", "dirname", "realpath", "uname", "which",
				},
			},
			"args": {
				Type:        "array",
				Description: "Each flag and path as its own string. Paths are relative, with no leading /.",
				Items:       &Property{Type: "string"},
			},
		},
		Required: []string{"command"},
	},
}

var GetWeatherTool = Tool{
	Name:        "get_weather",
	Description: "Hourly weather forecast. Total rainfall is rain + showers (mm). Index i in every returned array is the hour time[i].",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"location": {
				Type:        "string",
				Description: "City and full country name, e.g. \"London, United Kingdom\". For a whole country, use its capital. Defaults to Singapore.",
			},
			"forecast_days": {
				Type:        "integer",
				Description: "1 to 16. 1 is today only, 2 includes tomorrow.",
			},
			"hourly": {
				Type:        "array",
				Description: "Variables to return",
				Items: &Property{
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

var EditFileTool = Tool{
	Name:        "edit_file",
	Description: "Replace old_string with new_string in an existing file. Read the file first. To insert, repeat old_string in new_string along with the new text.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"path": {
				Type:        "string",
				Description: "Relative to the sandbox folder, no leading /",
			},
			"old_string": {
				Type:        "string",
				Description: "Exact text, including whitespace. Must match only once unless replace_all is true, so include nearby lines. \"\" inserts at the top of the file.",
			},
			"new_string": {
				Type:        "string",
				Description: "\"\" deletes old_string",
			},
			"replace_all": {
				Type:        "boolean",
				Description: "Replace every match. Default false.",
			},
		},
		Required: []string{"path", "old_string", "new_string"},
	},
}

var WriteFileTool = Tool{
	Name:        "write_file",
	Description: "Create a file, or overwrite all of an existing one. Use edit_file to change part of a file. The parent folder must exist; make it with bash mkdir -p.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"path": {
				Type:        "string",
				Description: "Relative to the sandbox folder, no leading /",
			},
			"content": {Type: "string", Description: "Full text of the file"},
		},
		Required: []string{"path", "content"},
	},
}

var BashTool = Tool{
	Name:        "bash",
	Description: "Run a bash command in the sandbox folder. Prefer the file tools for reading and editing files. Use relative paths. Each call is a new shell, so cd does not carry over; chain with &&. Killed after 60 seconds. No interactive programs or servers.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"command": {Type: "string"},
		},
		Required: []string{"command"},
	},
}

var CalculatorTool = Tool{
	Name:        "calculator",
	Description: "Evaluate a SymPy expression exactly. Use it for all arithmetic, algebra and calculus. Write 2*x not 2x, 1234 not 1,234, 0.15*200 not 15%*200, and Eq(a, b) not a = b. Angles are radians: sin(rad(30)). log(x) is natural; log(x, 10) is base 10.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"expression": {
				Type:        "string",
				Description: "e.g. \"2**100\", \"solve(Eq(2*x + 3, 11), x)\", \"integrate(x**2, (x, 0, 3))\"",
			},
		},
		Required: []string{"expression"},
	},
}