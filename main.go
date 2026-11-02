package main


// Items

type items struct {
	name string
	count int
	note string
}

// Hotbar

type Hotbar [5]items

// Inventory

type Inventory []items

