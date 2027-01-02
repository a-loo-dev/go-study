package main

import (
	"fmt"
	"sync"
	"strings"
)

var bufferPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 1024)
		return &b
	},
}

func ProcessString(s string) string {
	buf := bufferPool.Get().(*[]byte)
	defer bufferPool.Put(buf)
	*buf = (*buf)[:0]
	s = strings.ToUpper(s)
	*buf = append(*buf, s...)
	return string(*buf)
}

func main() {
	examples := []string{
		"hello, world!",
		"gopher",
		"lorem ipsum dolor sit amet",
	}

	for _, s := range examples {
		processed := ProcessString(s)
		fmt.Printf("Original: %q\nProcessed: %q\n\n", s, processed)
	}
}
