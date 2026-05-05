package main

import (
	"regexp"
	"strings"
)

func cleanInput(text string) []string {
	withoutSyms := regexp.MustCompile(`[,!@#$%^&*()]`).ReplaceAllString(text, "")
	inputs := strings.Fields(strings.ToLower(withoutSyms))
	return inputs
}
