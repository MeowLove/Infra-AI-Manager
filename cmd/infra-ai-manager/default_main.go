//go:build !gui && !mcp

package main

import "fmt"

func main() {
	fmt.Println("Build with an entry-point tag: go build -tags gui ./cmd/infra-ai-manager or go build -tags mcp ./cmd/infra-ai-manager")
}
