package main

import (
	"os"
	"strings"
	"fmt"
	"path/filepath"
	"sync"
)

type Result struct {
	Path  string
	Words int
	Err   error
}

func countWords(path string) (int, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return 0, err
	}

	text := string(data)
	words := strings.Fields(text)

	return len(words), nil
}

func main() {
	entries, err := os.ReadDir("./files")

	if err != nil {
		fmt.Printf("что-то не так: %v", err)
		return
	}

	ch := make(chan Result)
	var wg sync.WaitGroup

	for _, entry := range entries {
    	if filepath.Ext(entry.Name()) == ".txt" && 
    		!entry.IsDir() {
    			path := filepath.Join("./files", entry.Name())
    			wg.Add(1)
    			go func() {
    				defer wg.Done()
    				wordsCount, err := countWords(path)
    				ch <- Result{
    					Path: path,
    					Words: wordsCount,
    					Err: err,
    				}
    			}()
    		}
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	var resultWordsStat int
	var resultFilesStat int

	for val := range ch {
		if val.Err != nil {
			fmt.Printf("%v\n",val.Err)
			continue
		}
		fmt.Printf("%+v\n",val)
		resultWordsStat += val.Words
		resultFilesStat++
	}

	println(resultFilesStat)
	println(resultWordsStat)
}
