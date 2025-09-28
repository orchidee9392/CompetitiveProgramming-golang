package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

var (
	reader = bufio.NewReader(os.Stdin)
	writer = bufio.NewWriter(os.Stdout)
)

func print(args ...interface{}) {
	fmt.Fprintln(writer, args...)
}

// next reads the next whitespace-delimited token.
func next() string {
	var (
		buf     []byte
		inToken bool
	)

	for {
		b, err := reader.ReadByte()
		if err != nil {
			if len(buf) > 0 {
				return string(buf)
			}
			return ""
		}

		if b <= ' ' {
			if inToken {
				return string(buf)
			}
			continue
		}

		buf = append(buf, b)
		inToken = true
	}
}

func nextArray(n int) []string {
	vals := make([]string, n)
	for i := range vals {
		vals[i] = next()
	}
	return vals
}

func nextInt() int {
	s, err := strconv.Atoi(next())
	if err != nil {
		panic(err)
	}
	return s
}

func nextIntArray(n int) []int {
	vals := make([]int, n)
	for i := range vals {
		vals[i] = nextInt()
	}
	return vals
}

func main() {
	defer writer.Flush()
	execute()
}

func execute() {
	
}
