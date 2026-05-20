package main

import (
	"strings"
)

func cleanInput(text string) []string {
	lowerS := strings.ToLower(text)
	trimS := strings.TrimSpace(lowerS)
	s := strings.Split(trimS, " ")
	return s
}
