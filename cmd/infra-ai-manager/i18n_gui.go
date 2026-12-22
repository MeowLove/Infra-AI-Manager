//go:build gui

package main

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type localizedMessagePattern struct {
	key     string
	pattern *regexp.Regexp
	indexes []int
}

var guiMessages, guiMessagePatterns = loadGUIMessages()

func loadGUIMessages() (map[string]map[string]string, []localizedMessagePattern) {
	data, err := webFiles.ReadFile("web/locales.json")
	if err != nil {
		panic(err)
	}
	var messages map[string]map[string]string
	if err := json.Unmarshal(data, &messages); err != nil {
		panic(err)
	}
	keys := make([]string, 0, len(messages["en"]))
	for key := range messages["en"] {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(left, right int) bool { return len(keys[left]) > len(keys[right]) })
	placeholder := regexp.MustCompile(`\{(\d+)\}`)
	var patterns []localizedMessagePattern
	for _, key := range keys {
		matches := placeholder.FindAllStringSubmatchIndex(key, -1)
		if len(matches) == 0 {
			continue
		}
		var pattern strings.Builder
		pattern.WriteString("^")
		position := 0
		var indexes []int
		for _, match := range matches {
			pattern.WriteString(regexp.QuoteMeta(key[position:match[0]]))
			pattern.WriteString(`([\s\S]*?)`)
			index, _ := strconv.Atoi(key[match[2]:match[3]])
			indexes = append(indexes, index)
			position = match[1]
		}
		pattern.WriteString(regexp.QuoteMeta(key[position:]))
		pattern.WriteString("$")
		patterns = append(patterns, localizedMessagePattern{key: key, pattern: regexp.MustCompile(pattern.String()), indexes: indexes})
	}
	return messages, patterns
}

func translateGUIMessage(locale, message string) string {
	messages := guiMessages[locale]
	if messages == nil {
		messages = guiMessages["en"]
	}
	if translated, exists := messages[message]; exists {
		return translated
	}
	for _, entry := range guiMessagePatterns {
		matches := entry.pattern.FindStringSubmatch(message)
		if matches == nil {
			continue
		}
		replacements := make([]string, 0, len(entry.indexes)*2)
		for position, index := range entry.indexes {
			replacements = append(replacements, "{"+strconv.Itoa(index)+"}", matches[position+1])
		}
		template, exists := messages[entry.key]
		if !exists {
			template = guiMessages["en"][entry.key]
		}
		return strings.NewReplacer(replacements...).Replace(template)
	}
	return message
}

func desktopMessage(message string) string {
	locale := "en"
	if path, err := applicationConfigPath(); err == nil {
		if config, err := readApplicationConfig(path); err == nil {
			locale = config.Language
		}
	}
	return translateGUIMessage(locale, message)
}

func workspaceWindowName(workspace workspaceIdentity) string {
	name := workspace.Name
	if workspace.MCPName == "" {
		name = desktopMessage("Unregistered workspace")
	} else if workspace.ID == "" {
		name = desktopMessage("Default workspace")
	}
	if workspace.Description != "" {
		name += " · " + workspace.Description
	}
	return name
}
