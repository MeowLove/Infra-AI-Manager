//go:build !gui && !mcp

package main

import "fmt"

func main() {
	fmt.Println("请使用带构建标签的入口：go build -tags gui ./cmd/infra-ai-manager 或 go build -tags mcp ./cmd/infra-ai-manager")
}
