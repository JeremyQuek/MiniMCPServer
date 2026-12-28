package main

import (
	"log/slog"
	"os"
)

/*
┌────────────┬────────────────────────────────────┬───────────────────────────────────────────────┐
│    Tool    │            What it does            │                      Why                      │
├────────────┼────────────────────────────────────┼───────────────────────────────────────────────┤
│ fetch      │ Download a URL and return its      │ Basic page reading without spending Tavily    │
│            │ text/markdown                      │ credits on extract                            │
├────────────┼────────────────────────────────────┼───────────────────────────────────────────────┤
│ wikipedia  │ Look up a topic through            │ Reliable facts, no key                        │
│            │ Wikipedia's free API               │                                               │
├────────────┼────────────────────────────────────┼───────────────────────────────────────────────┤
│ weather    │ Forecast from Open-Meteo (free, no │ A common question local models can't answer   │
│            │  key)                              │                                               │
├────────────┼────────────────────────────────────┼───────────────────────────────────────────────┤
│ calculator │ Evaluate math expressions exactly  │ Local models make arithmetic mistakes         │
├────────────┼────────────────────────────────────┼───────────────────────────────────────────────┤
│ time       │ Current time, time zones, date     │ Small but used constantly                     │
│            │ differences                        │                                               │
└────────────┴────────────────────────────────────┴───────────────────────────────────────────────┘

2. Uses your Tavily key

┌──────────┬────────────────────────────────────────────────────────────────────┐
│   Tool   │                          Tavily endpoint                           │
├──────────┼────────────────────────────────────────────────────────────────────┤
│ crawl    │ follows links across a site, e.g. "read these docs"                │
├──────────┼────────────────────────────────────────────────────────────────────┤
│ map      │ lists the pages on a site                                          │
├──────────┼────────────────────────────────────────────────────────────────────┤
│ research │ deep multi-step research. Uses the most credits, so keep it opt-in │
└──────────┴────────────────────────────────────────────────────────────────────┘

3. Local machine (useful but needs guardrails)

┌──────────────────────┬──────────────────────────────────────────────────────────────────────────┐
│         Tool         │                                Guardrail                                 │
├──────────────────────┼──────────────────────────────────────────────────────────────────────────┤
│ read_file /          │ only inside one folder you choose, e.g. ~/Documents/ai-files             │
│ list_files           │                                                                          │
├──────────────────────┼──────────────────────────────────────────────────────────────────────────┤
│ notes                │ append and search a markdown file, as long-term memory                   │
├──────────────────────┼──────────────────────────────────────────────────────────────────────────┤
│ service_status       │ reads ServiceDeck's stats CSVs, so the model can answer "is LM Studio    │
│                      │ healthy?"                                                                │
├──────────────────────┼──────────────────────────────────────────────────────────────────────────┤
│ shell                │ Skip unless it only runs commands from a fixed list. It's the riskiest   │
│                      │ tool by far.                                                             │
└──────────────────────┴──────────────────────────────────────────────────────────────────────────┘

*/

var tavilyKey = os.Getenv("TAVILY_API_KEY")
var mcpsrv *MCPServer

func main() {
	level := slog.LevelInfo
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
	if tavilyKey == "" {
		slog.Warn("TAVILY_API_KEY is not set; search and extract will fail")
	}

	fn:=func() ([]byte,error) {
		return nil,nil
	}

	tools := []*func() ([]byte,error) {
		&fn,
	}

	mcpsrv = NewMCPServer("127.0.0.1:8080", tools)
	mcpsrv.Start()
}

