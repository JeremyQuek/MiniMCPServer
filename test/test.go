package main

import "time"
import "fmt"
import "os/exec"

func main() {
	fmt.Println(time.Now())
	ls := exec.Command("ls", "/Users/datou/desktop/projects/mcp")
	fmt.Println(ls.Path)	
	buf,err := ls.Output()
	if (err!=nil) {
		fmt.Println(err)
	} else {
		fmt.Println(string(buf))
	}
}