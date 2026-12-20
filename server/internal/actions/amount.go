package actions

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

var amountPattern = regexp.MustCompile(`^[0-9]{1,9}(\.[0-9]{1,2})?$`)

// Amount is an amount of money as MissionFlow writes it, with two
// decimals, or an error when it isn't a positive amount.
func Amount(text string) (string, error) {
	text = strings.TrimSpace(text)
	if !amountPattern.MatchString(text) {
		return "", fmt.Errorf("'%s' isn't an amount like 25 or 25.00", text)
	}
	value, _ := new(big.Rat).SetString(text)
	if value.Sign() <= 0 {
		return "", errors.New("the amount must be more than zero")
	}
	return value.FloatString(2), nil
}

// CompareAmounts compares two amounts as numbers, so 25 and 25.00 are the
// same: -1, 0 or 1, and false if either isn't a number.
func CompareAmounts(a, b string) (int, bool) {
	x, xok := new(big.Rat).SetString(strings.TrimSpace(a))
	y, yok := new(big.Rat).SetString(strings.TrimSpace(b))
	if !xok || !yok {
		return 0, false
	}
	return x.Cmp(y), true
}
