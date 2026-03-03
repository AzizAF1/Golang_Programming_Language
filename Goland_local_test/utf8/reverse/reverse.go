//go:build !solution

package reverse

import (
	"strings"

	"github.com/rivo/uniseg"
)

func Reverse(input string) string {
	if input == "" {
		return ""
	}

	var clusters []string
	graphemes := uniseg.NewGraphemes(input)
	for graphemes.Next() {
		clusters = append(clusters, graphemes.Str())
	}

	for i, j := 0, len(clusters)-1; i < j; i, j = i+1, j-1 {
		clusters[i], clusters[j] = clusters[j], clusters[i]
	}

	return strings.Join(clusters, "")
}
