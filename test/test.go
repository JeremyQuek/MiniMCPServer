package main

import "fmt"
import "os"
import "bytes"
import "slices"
import "errors"

var path string = "/Users/datou/Desktop/projects/mcp/test/sandbox/test.txt"

func main() {
	editFiles(path, []byte(" GOOFY!"), []byte("fwekfodewkdwe!"), false) 
}

func editFiles(filepath string, old_string, new_string []byte, replace_all bool) ([]byte, error) {
	f, err := os.OpenFile(filepath, os.O_RDWR,0644)
	if err!=nil {
		fmt.Println("failed to open file")
		return nil, err
	}
	defer f.Close()

	buf:= make([]byte,1000)

	n, err := f.Read(buf)
	if err!=nil {
		fmt.Println("failed to read from file")
		return nil, err
	}

	buf = buf[:n]

	fmt.Printf("Read %d byte.\nFile content is:\n[%s]\n", n, buf)

	found := bytes.Index(buf, old_string) 

	if found!=-1 {
		fmt.Printf("Found first occurance of byte pattern at index %d\n", found)
	} else {
		fmt.Println("no such instance of byte pattern found in this file")
		//Handle later
		return nil, errors.New("no pattern of old_string found in file")
	}

	buf = slices.Replace(buf, found, found + len(old_string), new_string...)

	n, err = f.WriteAt(buf[found:], int64(found))
	if err!=nil {
		fmt.Println("failed to write to file")
		return nil, err
	}

	if err := f.Truncate(int64(len(buf))); err != nil {
		fmt.Println("failed to truncate file")
		return nil, err
	}

	fmt.Println("Rewritten file in place")
	return buf, nil
}