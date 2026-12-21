package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Gunakan argumen/format penulisan: go run . path/to/input.cpp")
		return
	}

	isiFile, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("File tidak ditemukan!")
		return
	}

	kata := Splitter(string(isiFile))

	toks, ok := Tokenize(kata)
	if !ok {
		fmt.Println("Syntax Error")
		return
	}

	names := make([]string, len(toks))
	for i, t := range toks {
		names[i] = string(t)
	}
	fmt.Println("[" + strings.Join(names, ", ") + "]")
}