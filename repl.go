package main

import (
	"strings"
)

func cleanInput(text string) []string {
	output := make([]string, 0)
	for word := range strings.FieldsSeq(text) {
		output = append(output, strings.ToLower(word))
	}
	return output
}
