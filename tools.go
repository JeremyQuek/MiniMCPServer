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
	"context"
	"net/url"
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

type geocodeData struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func geocodeAPI(city string) (geocodeData, error) {
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://geocoding-api.open-meteo.com/v1/search?count=1&name=" + url.QueryEscape(city))
	if err != nil {
		return geocodeData{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return geocodeData{}, fmt.Errorf("geocoding returned HTTP %d", resp.StatusCode)
	}

	var body struct {
		Results []geocodeData `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return geocodeData{}, err
	}
	if len(body.Results) == 0 {
		return geocodeData{}, fmt.Errorf("no place called %q, try a nearby city", city)
	}
	return body.Results[0], nil
}

func getWeather(location string, days int, hourly map[string]bool) ([]byte, error){
	info,err:=geocodeAPI(location)
	if err!=nil {
		return nil, err
	}
	
	lat,lon:=info.Latitude, info.Longitude
	
	args := []string{
		"-sG", "https://api.open-meteo.com/v1/forecast",
		"-d", "latitude=" + strconv.FormatFloat(lat, 'f', -1, 64),
		"-d", "longitude=" + strconv.FormatFloat(lon, 'f', -1, 64),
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
	args = append(args, "timezone=auto")
	cmd := exec.Command("curl", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout= &stdout
	cmd.Stderr= &stderr
	err = cmd.Run()

	if err != nil {
		return nil, fmt.Errorf("%s failed: %w\n%s", "curl", err, stderr.String())
	}

	result := stdout.String()
	if stderr.Len() > 0 {
		result += "\n[stderr]\n" + stderr.String()
	}
	return []byte(result), nil
}

const sympyScript = `
import sys
from sympy import sympify, N, Expr
r = sympify(sys.argv[1])
print("exact:", r)
if isinstance(r, Expr):
    print("decimal:", N(r))
`

var PYTHON3 = os.Getenv("PYTHON3")

func calculateTool(expression string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, PYTHON3, "-I", "-c", sympyScript, expression)
	cmd.Env = []string{}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("calculation failed: %w\n%s", err, out)
	}
	return out, nil
}

var sandBoxPath string = os.Getenv("SANDBOX")
var sandboxHandler string= os.Getenv("HANDLER")

func readFile(command string, args []string) ([]byte, error) {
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

// func createFile(command string, args []string) ([]byte, error) {
// 	allowed := map[string][]string{
// 		"mkdir": {"-p"},
// 		"touch": {},
// 		"cp":    {"-r", "-R", "-n"},
// 		"mv":    {"-n"},
// 	}

// 	flags, ok := allowed[command]
// 	if !ok {
// 		return nil, fmt.Errorf("command %q is not allowed", command)
// 	}

// 	for _, a := range args {
// 		if strings.HasPrefix(a, "-") && !slices.Contains(flags, a) {
// 			return nil, fmt.Errorf("flag %q is not allowed for %s", a, command)
// 		}
// 	}

// 	argv := append([]string{command}, args...)
// 	cmd := exec.Command(sandboxHandler, argv...)
	
// 	var stdout, stderr bytes.Buffer
// 	cmd.Stdout = &stdout
// 	cmd.Stderr = &stderr

// 	err := cmd.Run()

// 	if err != nil {
// 		return nil, fmt.Errorf("%s failed: %w\n%s", command, err, stderr.String())
// 	}

// 	result := stdout.String()
// 	if stderr.Len() > 0 {
// 		result += "\n[stderr]\n" + stderr.String()
// 	}
// 	return []byte(result), nil
// }

/*
Searches and repalces the first instance of old_string to new_string, or all instances if replace_all = true
The search looks for an exact byte match, down to the type of whitespace present (e.g 4 spaces != 1 tab)

Edit Mode
Set old_string, new string as per normal

Writw Mode:
Set new_string = old_string\n + new string, so that old string gets replaced with itself + new

Delete Mode:
Set new_string = "", so that all old string gets replaced with ""
*/

func findAll(s []byte, pattern []byte) []int{
	tmp := s
	idx,prev := 0,0
	occurences:=[]int{}

	for idx!=-1{
		idx = bytes.Index(tmp, pattern)
		if idx!=-1 {
			tmp = tmp[idx+len(pattern):]
		
			occurences = append(occurences, idx+prev)
			prev += idx+len(pattern)
		}
	}
	return occurences 
}

func replaceAll(s *[]byte, old_pattern []byte, new_pattern []byte, indexes []int) {
    src := *s
    parts := [][]byte{src[:indexes[0]]}

    for i, idx := range indexes {
        parts = append(parts, new_pattern)

        if idx+len(old_pattern) == len(src) {
            continue
        }

        nxt_idx := len(src)
        if i < len(indexes)-1 {
            nxt_idx = indexes[i+1]
        }

        parts = append(parts, src[idx+len(old_pattern):nxt_idx])
    }

    result := []byte{}
    for _, arr := range parts {
        result = append(result, arr...)
    }

    *s = result
}

func openInSandbox(path string) (*os.File, error) {
	root, err := os.OpenRoot(sandBoxPath)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.OpenFile(strings.TrimLeft(path, "/"), os.O_RDWR, 0)
}

func editFile(filepath string, old_string, new_string []byte, replace_all bool) ([]byte, error) {
	if replace_all && len(old_string) == 0 {
		return nil, errors.New("old_string cannot be empty when replace_all is true")
	}

	f, err := openInSandbox(filepath)
	// f, err := os.OpenFile(sandBoxPath + "/" + filepath, os.O_RDWR,0644)
	if err!=nil {
		fmt.Println("error: failed to open file")
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	fileSize:=info.Size()
	if err!=nil {
		fmt.Println("error: failed to open file")
		return nil, err
	}

	buf:= make([]byte,fileSize)

	n, err := f.Read(buf)

	if err!=nil {
		fmt.Println("error:", err)
		return nil, err
	}

	if int64(n) <fileSize {
		return nil, errors.New("failed to read file")
	}

	var occurences []int
	if len(old_string) == 0 {
		occurences = []int{0} 
	} else {
		occurences = findAll(buf, old_string)
	}

	if len(occurences)==0 {
		return nil, errors.New("old string is not found in the file, the match must be byte-exact including whitespace type")
	}
	if !replace_all {
		if len(occurences)>1 {
			return nil, errors.New("old string must be unique if replace_all = false, provide more surrounding context")
		}

		idx :=occurences[0]
		buf = slices.Replace(buf, idx, idx+len(old_string), new_string...)
		n, err = f.WriteAt(buf[idx:], int64(idx))
		if err!=nil {
			fmt.Println("error: failed to write to file")
			return nil, err
		}

		if n!=len(buf)-idx {
			return nil, errors.New("write operation failed midway, file may be incomplete state")
		}

		if len(new_string)<len(old_string) { 
			size_diff := int64(len(old_string) -len(new_string))
			if err := f.Truncate(fileSize - size_diff); err != nil {
				fmt.Println("error: failed to truncate file")
				return nil, err
			}
		}

		return []byte("Successfully edited file in place"), nil
	}

	if len(occurences)==0 {
		return nil, errors.New("old string is not found in the file, the match must be byte-exact including whitespace type")
	}

	replaceAll(&buf, old_string, new_string, occurences)

	n, err = f.WriteAt(buf[occurences[0]:], int64(occurences[0]))
	if err!=nil {
		fmt.Println("error: failed to write to file")
		return nil, err
	}

	if n!=len(buf) - occurences[0] {
		return nil, errors.New("write operation failed midway, file may be incomplete state")
	}

	if len(new_string)<len(old_string) { 
		size_diff := int64((len(old_string) -len(new_string)) * len(occurences))
		if err := f.Truncate(fileSize - size_diff); err != nil {
			fmt.Println("error: failed to truncate file")
			return nil, err
		}
	}

	return []byte("Successfully edited file in place"), nil
}

func createInSandbox(path string) (*os.File, error) {
	root, err := os.OpenRoot(sandBoxPath)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.OpenFile(strings.TrimLeft(path, "/"), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
}

func writeFile(filepath string, content []byte) ([]byte, error) {
	f, err := createInSandbox(filepath)
	if err!=nil {
		fmt.Println("error: failed to open file")
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	fileSize:=info.Size()
	if err!=nil {
		fmt.Println("error: failed to open file")
		return nil, err
	}

	n, err := f.WriteAt(content, fileSize)
	if err!=nil {
		fmt.Println("error: failed to write to file")
		return nil, err
	}

	if n!=len(content){
		return nil, errors.New("write operation failed midway, file may be incomplete state")
	}
	return []byte("Successfully wrote to file"), nil
}

func runBash(command string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, sandboxHandler, "bash", "-c", command)
	cmd.WaitDelay = 2 * time.Second

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("bash timed out after 60s\nstdout: %s\nstderr: %s",
			stdout.String(), stderr.String())
	}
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


