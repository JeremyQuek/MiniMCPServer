package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)


func getTimeNow(location_name string) ([]byte, error) {
	cur_time := time.Now()

	if location_name =="local" {
		return []byte(cur_time.String()), nil
	}

	location, err := time.LoadLocation(location_name)
	if err!=nil {
			return nil, err
	}
	return []byte(cur_time.In(location).String()), nil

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


func getWeather(days int, hourly map[string]bool) ([]byte, error){
	args := []string{
		"-sG", "https://api.open-meteo.com/v1/forecast",
		"-d", "latitude=1.35",
  		"-d", "longitude=103.82",
	}

	hourly_stats := "hourly="
	for k,v := range(hourly) {
		if v {
			hourly_stats += k
			hourly_stats += ","
		}
	}
	hourly_stats = strings.TrimSuffix(hourly_stats, ",")

	args = append(args, "-d")
	args = append(args, hourly_stats)

	forecast_days := "forecast_days=" + strconv.Itoa(days)

	args = append(args, "-d")
	args = append(args, forecast_days)
	
	args = append(args, "--data-urlencode")
	args = append(args, "timezone=Asia/Singapore")
	cmd := exec.Command("curl", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout= &stdout
	cmd.Stderr= &stderr
	err := cmd.Run()

	if err != nil {
		return nil, fmt.Errorf("%s failed: %w\n%s", "curl", err, stderr.String())
	}

	result := stdout.String()
	if stderr.Len() > 0 {
		result += "\n[stderr]\n" + stderr.String()
	}
	return []byte(result), nil
}

var sandboxHandler string= os.Getenv("HANDLER")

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

	// cmd := exec.Command(command, args...)
	// cmd.Dir = "/Users"

	argv := append([]string{command}, args...)
	cmd := exec.Command(sandboxHandler, argv...)
	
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

func writeCommand(command string, args []string) ([]byte, error) {
	allowed := map[string][]string{
		"mkdir": {"-p"},
		"touch": {},
		"cp":    {"-r", "-R", "-n"},
		"mv":    {"-n"},
	}

	flags, ok := allowed[command]
	if !ok {
		return nil, fmt.Errorf("command %q is not allowed", command)
	}

	for _, a := range args {
		if strings.HasPrefix(a, "-") && !slices.Contains(flags, a) {
			return nil, fmt.Errorf("flag %q is not allowed for %s", a, command)
		}
	}

	argv := append([]string{command}, args...)
	cmd := exec.Command(sandboxHandler, argv...)
	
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

/*
Searches and repalces the first instance of old_string to new_string, or all instances if replace_all = true
The search looks for an exact byte match, down to the type of whitespace present (e.g 4 spaces != 1 tab)

Append Mode:
Set old_string = ""

Edit Mode
Set old_string to be replaced by new_string

Delete Mode:
Set new_string = ""
*/

func editFiles(filepath, new_string, old_string string, replace_all bool) ([]byte, error) {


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



