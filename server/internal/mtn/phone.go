package mtn

import (
	"errors"
	"regexp"
	"strings"
)

// MTN Cameroon prefixes: 67x, 68x and 650-654.
var cameroonMTN = regexp.MustCompile(`^237(6[78]\d{7}|65[0-4]\d{6})$`)

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeCameroon turns "+237 670 00 00 01", "00237670000001" or "670000001"
// into "237670000001" and rejects anything that is not an MTN Cameroon number.
func NormalizeCameroon(input string) (string, error) {
	d := digitsOnly(input)
	d = strings.TrimPrefix(d, "00")
	if len(d) == 9 {
		d = "237" + d
	}
	if !cameroonMTN.MatchString(d) {
		return "", errors.New("enter a valid MTN Cameroon number (e.g. 670 00 00 01)")
	}
	return d, nil
}

// NormalizeSandbox accepts any plausible MSISDN, because MTN's sandbox uses its own
// fixed test numbers (e.g. 46733123450) that are not Cameroon numbers.
func NormalizeSandbox(input string) (string, error) {
	d := digitsOnly(input)
	if len(d) < 6 || len(d) > 15 {
		return "", errors.New("enter a valid phone number")
	}
	if len(d) == 9 && strings.HasPrefix(d, "6") {
		d = "237" + d
	}
	return d, nil
}
