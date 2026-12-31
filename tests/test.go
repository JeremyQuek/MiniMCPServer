package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"
)

var path string = "/Users/datou/Desktop/projects/mcp/test/sandbox/test.txt"

func main() {
	res, err:= editFile(path, []byte("GOOFY!"), []byte("fwekfodewkdwe!"), true) 
	if err==nil {
		fmt.Println(string(res))
	} else {
		fmt.Println(err)
	}
}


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

func editFile(filepath string, old_string, new_string []byte, replace_all bool) ([]byte, error) {
	f, err := os.OpenFile(filepath, os.O_RDWR,0644)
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

	if !replace_all {
		idx := bytes.Index(buf, old_string)

		if idx==-1 {
			fmt.Println("error: old string not found")
			return nil, errors.New("old string is not found in the file, the match must be byte-exact including whitespace type")
		}  
		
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

	occurences :=findAll(buf, old_string)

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