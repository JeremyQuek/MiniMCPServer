package main

import (
	"os/exec"
	"errors"
	"time"
	"net/http"
	"fmt"
	"encoding/json"
	"io"
	"bytes"
	"strings"
)


func getTimeNow() ([]byte, error) {
	return []byte(time.Now().String()), nil
}

// doTavily sends the request and returns the body, or an error for network failures / non-200 replies.
func doTavily(req *http.Request) ([]byte, error) {
	req.Header.Add("Authorization", "Bearer "+tavilyKey)
	req.Header.Add("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	resp_body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tavily HTTP %d: %.200s", resp.StatusCode, resp_body)
	}
	return resp_body, nil
}


func searchTavily(query string) ([]byte, error) {
	url := "https://api.tavily.com/search"

	body, _ := json.Marshal(map[string]any{
	"query":        query,
	"search_depth": "basic",
	"max_results":  10,
	})

	payload := bytes.NewReader(body)

	req, _ := http.NewRequest("POST", url, payload)

	return doTavily(req)
}

func extractTavily(urls []string) ([]byte, error) {
	url := "https://api.tavily.com/extract"

	body, _ := json.Marshal(map[string]any{
	"urls":        urls,
	"extract_depth": "basic",
	"format": "markdown",
	})

	payload := bytes.NewReader(body)

	req, _ := http.NewRequest("POST", url, payload)

	return doTavily(req)
}

func searchWikipedia(search string, title string, introOnly bool) ([]byte, error) {
	if title == "" && search == "" {
		return nil, errors.New("provide either search or title")
	}

	args := []string{
		"-sf",
		"-A", "MyAgent/1.0 (jeremyqjs@gmail.com)",
		"-G", "https://en.wikipedia.org/w/api.php",
		"-d", "action=query",
		"-d", "format=json",
		"-d", "formatversion=2",
	}

	if title != "" {
		args = append(args,
			"-d", "prop=extracts",
			"-d", "explaintext=1",
			"-d", "redirects=1",
			"--data-urlencode", "titles="+title,
		)
		if introOnly {
			args = append(args, "-d", "exintro=1")
		}
	}

	if search != "" {
		args = append(args,
			"-d", "list=search",
			"-d", "srlimit=5",
			"--data-urlencode", "srsearch="+search,
		)
	}

	out, err := exec.Command("curl", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("curl: %w", err)
	}

	if search == "" && bytes.Contains(out, []byte(`"missing":true`)) {
		return []byte("No article with that exact title. Call again with search."), nil
	}
	return out, nil
}

func readCommand(command string, args []string) ([]byte, error) {
	allow_list := []string{
	// Browse
	"ls", "pwd", "du", "df",
	// Read
	"cat", "head", "tail", "nl", "wc", "cut",
	// Search
	"rg",
	// Inspect
	"stat", "diff", "cmp", "jq", "strings", "shasum",
	// Paths and system
	"basename", "dirname", "realpath", "uname", "which",
	}
	var allow = false 
	for _,v := range allow_list {
		if v==command {allow = true}
	}
	
	if !allow {
		return nil, errors.New("Command is not allowed")
	}

	block_args := map[string][]string{
		"rg": {"--pre", "--hostname-bin"},
	}
	for _, a := range args {
		for _, b := range block_args[command] {
			if strings.HasPrefix(a, b) {
				return nil, fmt.Errorf("argument %q is not allowed for %s", a, command)
			}
		}
	}

	cmd := exec.Command(command, args...)
	cmd.Dir = "/Users"
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	if err != nil {
		return nil, fmt.Errorf("%s failed: %w\n%s", command, err, stderr.String())
	}

	result := stdout.String()
	if stderr.Len() > 0 {
		result += "\n[stderr]\n" + stderr.String()
	}
	return []byte(result), nil
}

func runBash(command string) ([]byte, error) {
	cmd := exec.Command("bash", "-c", command)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("bash failed: %w\nstdout: %s\nstderr: %s",
			err, stdout.String(), stderr.String())
	}

	result := stdout.String()
	if stderr.Len() > 0 {
		result += "\n[stderr]\n" + stderr.String()
	}
	return []byte(result), nil
}