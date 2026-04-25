package transaction

import "time"

// Transaction represents a payment transaction shown in the dashboard and exported in reports.
type Transaction struct {
	ID     string
	Amount int64
	Date   time.Time
	Status string
}

type Repository interface {
	All() []Transaction
}

func Sum(items []Transaction) int64 {
	var total int64
	for _, item := range items {
		total += item.Amount
	}
	return total
}
