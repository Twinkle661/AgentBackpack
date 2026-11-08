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
		numInt, err := strconv.Atoi(input)
		if err != nil {
			return 0, "", err
		}
		returnInt = int64(numInt)

		returnStr, err = w.parserInt(input, devimal)
		if err != nil {
			return 0, "", err
		}
	} else {
		// Str to Int ("GBP", "12.30") => 1230
		returnStr = input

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

func (w Wallet) parserInt(input string, devimal int) (string, error) {

	if devimal == 0 {
		return input, nil
	}

	// Get Absolute and process absolute first
	re := regexp.MustCompile(`\d+`)
	absolute := re.FindString(input)

	var returnAb string

	numLen := len(absolute)
	if numLen > devimal {
		returnAb = absolute[:numLen-devimal] + "." + absolute[numLen-devimal:]
	} else {
		patchNumber := devimal - numLen + 1

		returnAb = strings.Repeat("0", patchNumber) + absolute
		returnAb = returnAb[:1] + "." + returnAb[1:]
	}

	re = regexp.MustCompile(`-`)
	if !re.MatchString(input) {
		return returnAb, nil
	} else {
		return "-" + returnAb, nil
	}
}