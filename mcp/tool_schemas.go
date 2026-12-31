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
	Name:        "extract_url",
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
	Name:        "get_time_now",
	Description: "Get the date time information of a location in the IANA Time Zone database, such as 'America/New_York'. If local location is required, pass 'local', it defaults to the local timezone Asia/Singapore, which is UTC+0800.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"location" : {
				Type: "string",
				Description: "IANA timezone name, e.g. 'America/New_York'. Pass 'local' for the server's timezone (Asia/Singapore).",
			},
		},
		Required: []string{"location"},
	},
}


var WikipediaTool = Tool{
	Name:        "search_wikipedia",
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

var ReadFileTool = Tool{
	Name:        "read_file",
	Description: "Run one read-only program and return its output. Allowed programs: ls, pwd, du, df, cat, head, tail, nl, wc, cut, rg, stat, diff, cmp, jq, strings, shasum, basename, dirname, realpath, uname, which. Nothing else will run. command is ONLY the program name; every flag and path goes in args as separate strings. Example: to run `ls -la notes`, send command \"ls\" and args [\"-la\", \"notes\"]. Never put spaces or flags in command. Starts in the sandbox folder. Use paths relative to it, e.g. \"notes/todo.md\", and never start a path with /. Shell syntax such as >, |, && and * does not work; use bash for that.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"command": {
				Type:        "string",
				Description: "Program name only, a single word with no spaces or flags, e.g. \"ls\". Not \"ls -la\".",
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
				Description: "Each flag and path as its own string, e.g. [\"-la\", \"notes\"]. Leave empty if none.",
				Items:       &Property{Type: "string"},
			},
		},
		Required: []string{"command"},
	},
}

var CreateFileTool = Tool{
	Name:        "create_file",
	Description: "Create empty files, make directories, and copy, move or rename files inside the sandbox folder. Runs one allow-listed program: mkdir, touch, cp or mv. command is ONLY the program name; every flag and path goes in args as separate strings. Example: to run `mkdir -p notes/2026`, send command \"mkdir\" and args [\"-p\", \"notes/2026\"]. Use paths relative to the sandbox folder, and never start a path with /; writes outside the sandbox are denied. cp and mv overwrite existing files unless you pass -n. This tool cannot write text into a file or delete files. To make a file with text in it, create it here with touch, then add the text with append_file. Shell syntax such as >, |, && and * does not work.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"command": {
				Type:        "string",
				Description: "Program name only: \"mkdir\", \"touch\", \"cp\" or \"mv\". Not \"mkdir -p\".",
				Enum:        []string{"mkdir", "touch", "cp", "mv"},
			},
			"args": {
				Type:        "array",
				Description: "Each flag and path as its own string, e.g. [\"-n\", \"a.txt\", \"backup/a.txt\"]. Allowed flags: mkdir -p; cp -r, -R, -n; mv -n; touch takes none.",
				Items:       &Property{Type: "string"},
			},
		},
		Required: []string{"command", "args"},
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
  
var EditFileTool = Tool{
	Name:        "edit_file",
	Description: "Edit a text file in the sandbox folder by replacing old_string with new_string. Read the file first and copy old_string exactly: the match is byte-exact, so 4 spaces is not a tab. old_string must match exactly once: if it matches more than once, the edit fails and nothing changes, so include enough surrounding lines to make it unique, or set replace_all to true to replace every match. To insert, set new_string to old_string plus the new text. To delete, set new_string to \"\". To write into an empty file, or insert at the very top of a file, set old_string to \"\". The file must already exist; use create_file with touch to make one.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"path": {
				Type:        "string",
				Description: "File to edit, relative to the sandbox folder, e.g. \"notes/todo.md\". Never start it with /.",
			},
			"old_string": {
				Type:        "string",
				Description: "Exact text to find, including indentation and newlines. Do not include line numbers.",
			},
			"new_string": {
				Type:        "string",
				Description: "Text to put in its place. Use \"\" to delete old_string.",
			},
			"replace_all": {
				Type:        "boolean",
				Description: "true replaces every match. false requires old_string to match exactly once. Defaults to false. Cannot be true if old_string is \"\".",
			},
		},
		Required: []string{"path", "old_string", "new_string"},
	},
}

var AppendFileTool = Tool{
	Name:        "append_file",
	Description: "Append text to the end of an existing file in the sandbox folder. This tool only appends: it never overwrites or changes what is already there. Use edit_file to change or delete existing text. The file must already exist; use create_file with touch to make one. No newline is added for you, so start content with \\n if the file does not already end with one.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"path": {
				Type:        "string",
				Description: "File to append to, relative to the sandbox folder, e.g. \"notes/todo.md\". Never start it with /.",
			},
			"content": {
				Type:        "string",
				Description: "Text to add to the end of the file.",
			},
		},
		Required: []string{"path", "content"},
	},
}

var BashTool = Tool{
	Name:        "bash",
	Description: "Run a bash command and return its output. Use it to build, test and run code, or when no other tool fits; prefer read_file, edit_file, append_file and create_file for files. Starts in the sandbox folder. Use paths relative to it, e.g. \"notes/todo.md\", and never start a path with /. Each call is a new shell, so cd and variables do not carry over; chain with && instead. Commands are killed after 60 seconds and cannot take input, so do not run servers or interactive programs.",
	InputSchema: InputSchema{
		Type: "object",
		Properties: map[string]Property{
			"command": {
				Type:        "string",
				Description: "The full command line, e.g. \"cd app && go test ./...\". Pipes, redirects and globs work.",
			},
		},
		Required: []string{"command"},
	},
}