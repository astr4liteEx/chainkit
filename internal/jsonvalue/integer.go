// Package jsonvalue provides exact JSON value helpers for the shared protocol.
package jsonvalue

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var number = regexp.MustCompile(`^(-?)(0|[1-9][0-9]*)(?:\.([0-9]+))?(?:[eE]([+-]?[0-9]+))?$`)

// Integer decodes a JSON Schema integer without float rounding. Decimal and
// exponent forms such as 1.0 and 10e-1 are integers too. Values outside the Go
// int range, and non-integral values, are refused.
func Integer(raw []byte) (int, error) {
	invalid := fmt.Errorf("expected an integer in range")
	parts := number.FindStringSubmatch(strings.TrimSpace(string(raw)))
	if parts == nil {
		return 0, invalid
	}
	digits := strings.TrimLeft(parts[2]+parts[3], "0")
	if digits == "" {
		return 0, nil
	}
	var exponent int64
	if parts[4] != "" {
		var err error
		exponent, err = strconv.ParseInt(parts[4], 10, 64)
		if err != nil {
			return 0, invalid
		}
	}
	fraction := int64(len(parts[3]))
	if exponent < fraction-int64(len(digits)) || exponent > fraction+19 {
		return 0, invalid
	}
	shift := int(exponent - fraction)
	if shift < 0 {
		cut := len(digits) + shift
		if strings.Trim(digits[cut:], "0") != "" {
			return 0, invalid
		}
		digits = digits[:cut]
	} else {
		if len(digits)+shift > 19 {
			return 0, invalid
		}
		digits += strings.Repeat("0", shift)
	}
	if len(digits) == 0 || len(digits) > 19 {
		return 0, invalid
	}
	n, err := strconv.Atoi(parts[1] + digits)
	if err != nil {
		return 0, invalid
	}
	return n, nil
}
