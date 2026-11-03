package wallet

import (
	"strings"
	"strconv"
	"errors"
)

// Currency devimals

var currencyDevimals = map[string]int {
	"JPY": 0,
	"KWD": 3,
}
func getDevimal(currency string) int {
	value, ok := currencyDevimals[currency]
	if ok {
		return value
	}

	return 2

}

// ParseAmount("GBP", "12.30") => 1230

func (w Wallet) parseAmount(currency string, amount string) (int64, error) {
	devimal := getDevimal(currency)

    parts := strings.Split(amount, ".")
    if len(parts[1]) != devimal {
        return 0, errors.New("")
    }

	numInt, err := strconv.Atoi(strings.Replace(amount, ".", "", 1))
	if err != nil {
		return 0, errors.New("")
	}

	return int64(numInt), nil
}

// FormatAmount("GBP", 1230)  => "12.30"

func (w Wallet) formatAmount(currency string, amount int64) (string, error) {
	devimal := getDevimal(currency)

	numStr := strconv.Itoa(int(amount))

	n := len(numStr)
	if n < devimal {
		return "0" + "." + numStr, nil
	}

	return numStr[:n-devimal] + "." + numStr[n-devimal:], nil
}
