package gold

import "errors"

// gold

type Gold map[string]int64

func (g *Gold) Set(currency string, amount int64) {
	g.Currency = currency
	g.Amount = amount
}

func (g *Gold) Add(currency string, amount int64) error {
	if 
	g.Amount += amount
}

func (g *Gold) Deduct(currency string, amount int64) error {
    if amount < 0 {
        return errors.New("negative deduction")
    }

    if g.Amount < amount {
        return errors.New("insufficient balance")
    }

	g.Amount -= amount
	return nil
}

// Currency parsing

var currencyDigits = map[string]int{
    "JPY": 0,
    "KWD": 3,
}

func CurrencyParse(currency string, value int) (int64, error) {

}

