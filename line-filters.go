package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		ucl := strings.ToUpper(scanner.Text())
		fmt.Fprint(os.Stdout, ucl, "\n")
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprint(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
