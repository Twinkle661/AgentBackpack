package wallet

import (
	"fmt"
	"regexp"
	"strings"
	"strconv"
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

func (w Wallet) AmountParser(currency string, input string) (int64, string, error) {
	// Input Verify
	re := regexp.MustCompile(`^-?\d+(\.\d+)?$`)
	if !re.MatchString(input) {
		err := fmt.Errorf(`[WARN] Wallet DB - AmountParser - amount input should be valid number: input = %s`, input)
		return 0, "", err
	}

	// Logic & Route
	devimal := getDevimal(currency)
	var returnInt int64 = 0
	var returnStr string = ""
	
	re = regexp.MustCompile(`\.\d+$`)
	isInt := !re.MatchString(input)

	if isInt {
		// Int to Str ("GBP", 1230)  => "12.30"
		n := len(input)
		if n <= devimal {
			patchNumber := devimal - n + 1

			re = regexp.MustCompile(`-`)
			if !re.MatchString(input) {
				input = strings.Repeat("0", patchNumber) + input
			} else {
				input = "-" + strings.Repeat("0", patchNumber) + strings.ReplaceAll(input, "-", "")
			}

			n = devimal + 1
		}

		if devimal == 0 {
			returnStr = input[:n-devimal] + input[n-devimal:]
		} else {
			returnStr = input[:n-devimal] + "." + input[n-devimal:]
		}

	} else {
		// Str to Int ("GBP", "12.30") => 1230
		parts := strings.Split(input, ".")
		if len(parts[1]) != devimal {
			err := fmt.Errorf(`[WARN] Wallet DB - AmountParser - input devimal not match currency: input = %s, expected devimals = %d`, input, devimal)
			return 0, "", err
		}

		numInt, err := strconv.Atoi(strings.Replace(input, ".", "", 1))
		if err != nil {
			return 0, "", err
		}

		returnInt = int64(numInt)
	}

	return returnInt, returnStr, nil
}
