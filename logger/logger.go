package logger

import "time"

type Logger struct {}

func (l Logger) Gold(action string, currency string, amount int64) {}

func (l Logger) Inventory() {}

func (l Logger) Error(category string, mes string) {}