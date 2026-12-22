package main

import (
	"strings"
	"unicode"
)

func searchTerms(query string) []string {
	terms := strings.Fields(strings.ToLower(query))
	unique := make([]string, 0, len(terms))
	seen := make(map[string]struct{}, len(terms))
	for _, term := range terms {
		if _, exists := seen[term]; exists {
			continue
		}
		seen[term] = struct{}{}
		unique = append(unique, term)
	}
	return unique
}

func searchValuesMatch(query string, values ...string) bool {
	for _, term := range searchTerms(query) {
		matched := false
		for _, value := range values {
			if searchTermMatches(value, term) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func searchTermMatches(value, term string) bool {
	value = strings.ToLower(value)
	if strings.Contains(value, term) {
		return true
	}
	query := []rune(term)
	if len(query) < 4 || len(query) > 128 || strings.IndexFunc(term, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	}) >= 0 {
		return false
	}
	for _, word := range strings.FieldsFunc(value, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	}) {
		if len([]rune(word)) <= 256 && fuzzySubstringMatch([]rune(word), query) {
			return true
		}
	}
	return false
}

func fuzzySubstringMatch(value, query []rune) bool {
	if len(query) == 0 || len(query) > len(value)+1 {
		return false
	}
	previousPrevious := make([]int, len(query)+1)
	previous := make([]int, len(query)+1)
	current := make([]int, len(query)+1)
	for index := range previous {
		previous[index] = index
	}
	for valueIndex, character := range value {
		current[0] = 0
		for queryIndex := 1; queryIndex <= len(query); queryIndex++ {
			cost := 0
			if query[queryIndex-1] != character {
				cost = 1
			}
			current[queryIndex] = min(
				previous[queryIndex]+1,
				current[queryIndex-1]+1,
				previous[queryIndex-1]+cost,
			)
			if valueIndex > 0 && queryIndex > 1 && character == query[queryIndex-2] && value[valueIndex-1] == query[queryIndex-1] {
				current[queryIndex] = min(current[queryIndex], previousPrevious[queryIndex-2]+1)
			}
		}
		if current[len(query)] <= 1 {
			return true
		}
		previousPrevious, previous, current = previous, current, previousPrevious
	}
	return false
}

func serverSearchValues(server Server) []string {
	values := []string{
		server.NameEn, server.NameZh, server.ID, server.Purpose, server.Provider,
		server.Region, server.RackPosition, server.SerialNumber, server.MACAddress,
		server.PurchaseWarrantyInfo, server.PublicIPv4, server.PublicIPv6, server.PrivateIP,
		server.CPUModel, server.Environment, server.Status, server.Type, server.OperatingSystem,
		server.OSVersion, server.Owner,
	}
	for _, tag := range server.Tags {
		values = append(values, tag)
	}
	for _, reference := range server.References {
		values = append(values, reference.Label, reference.Path)
	}
	for _, method := range server.AccessMethods {
		values = append(values, method.Protocol, method.AuthMode, method.Host, method.Port)
	}
	return values
}

func applicationSearchValues(application Application) []string {
	values := []string{
		application.Name, application.ID, application.Purpose, application.URL,
		application.Environment, application.ServerNameEn, application.ServerNameZh,
		application.Port, application.ServerID, application.Status, application.DeploymentMode, application.Platform,
	}
	for _, tag := range application.Tags {
		values = append(values, tag)
	}
	for _, reference := range application.References {
		values = append(values, reference.Label, reference.Path)
	}
	return values
}
