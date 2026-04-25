package format

import (
	"fmt"
	"strconv"
)

func BRL(cents int64) string {
	reais := cents / 100
	centavos := cents % 100
	return "R$ " + thousands(reais) + "," + fmt.Sprintf("%02d", centavos)
}

func thousands(value int64) string {
	raw := strconv.FormatInt(value, 10)
	if len(raw) <= 3 {
		return raw
	}

	var formatted []byte
	firstGroup := len(raw) % 3
	if firstGroup == 0 {
		firstGroup = 3
	}

	formatted = append(formatted, raw[:firstGroup]...)
	for i := firstGroup; i < len(raw); i += 3 {
		formatted = append(formatted, '.')
		formatted = append(formatted, raw[i:i+3]...)
	}

	return string(formatted)
}
