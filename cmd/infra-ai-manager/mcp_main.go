//go:build mcp

package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"time"
)

const mcpStartupBanner = `Infra AI Manager MCP` + "\nVersion: " + appVersion + `

With no arguments, this process runs the standard MCP stdio server for Codex,
Claude, and other AI agents. It waits for JSON-RPC messages on stdin.
Press Ctrl-C to stop.

Common commands:
  infra-ai-manager-mcp.exe help
  infra-ai-manager-mcp.exe list
  infra-ai-manager-mcp.exe search <query>
  infra-ai-manager-mcp.exe passwd <hostname|server-id|IP> --code <code>
  infra-ai-manager-mcp.exe apps [query]
  infra-ai-manager-mcp.exe app-passwd <application-id|name> --code <code>

The MCP server requires an existing data directory initialized by the GUI.
Use -data-dir <directory> when it is not beside this executable.`

func main() {
	dataDir, arguments, err := parseMCPArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(arguments) == 0 {
		fmt.Fprintln(os.Stderr, mcpStartupBanner)
		fmt.Fprintf(os.Stderr, "%s INFO infra-ai-manager-mcp MCP server starting\n", time.Now().UTC().Format(time.RFC3339Nano))
		err = runMCP(dataDir)
	} else {
		err = runMCPCommand(dataDir, arguments)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		waitForConsoleAfterMissingInventory(err)
		os.Exit(1)
	}
}

func waitForConsoleAfterMissingInventory(err error) {
	if !errors.Is(err, os.ErrNotExist) {
		return
	}
	stdin, stdinErr := os.Stdin.Stat()
	stderr, stderrErr := os.Stderr.Stat()
	if stdinErr != nil || stderrErr != nil || stdin.Mode()&os.ModeCharDevice == 0 || stderr.Mode()&os.ModeCharDevice == 0 {
		return
	}
	fmt.Fprintln(os.Stderr, "Press Enter to close this window.")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

func parseMCPArgs(arguments []string) (string, []string, error) {
	dataDir := ""
	commands := make([]string, 0, len(arguments))
	for index := 0; index < len(arguments); index++ {
		switch arguments[index] {
		case "-data-dir", "--data-dir":
			index++
			if index >= len(arguments) || arguments[index] == "" {
				return "", nil, errors.New("-data-dir requires a directory")
			}
			dataDir = arguments[index]
		default:
			commands = append(commands, arguments[index])
		}
	}
	return dataDir, commands, nil
}
