//go:build !gui && !mcp

package main

import "fmt"

func main() {
	fmt.Println("请使用带构建标签的入口：go build -tags gui ./ 或 go build -tags mcp ./")
}
