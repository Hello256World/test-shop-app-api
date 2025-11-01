package utils

import "strings"

func GenerateSKU(productName string, value ...string) string {
	base := strings.ToUpper(strings.ReplaceAll(productName, " ", ""))

	parts := []string{base}

	for _, val := range value {
		parts = append(parts, strings.ToUpper(val))
	}

	return strings.Join(parts, "-")
}
