//go:build !solution

package spacecollapse

import (
	"strings"
	"unicode"
)

func CollapseSpaces(input string) string {
	if input == "" {
		return ""
	}

	var sb strings.Builder
	inSpace := false

	for _, r := range input {
		if unicode.IsSpace(r) {
			if !inSpace {
				sb.WriteRune(' ')
				inSpace = true
			}
		} else {
			sb.WriteRune(r)
			inSpace = false
		}
	}
	return sb.String()
}
