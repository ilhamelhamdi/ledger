package main

import "errors"

type Entry struct {
	AccountID int64  `json:"account_id"`
	Direction string `json:"direction"`
	Amount    int64  `json:"amount"`
}

type Transaction struct {
	ID          int64   `json:"id"`
	Description string  `json:"description"`
	Entries     []Entry `json:"entries"`
}

func validate(t Transaction) error {
	if len(t.Entries) < 2 {
		return errors.New("need at least 2 entries")
	}
	debit, credit := int64(0), int64(0)

	for _, entry := range t.Entries {
		if entry.Amount <= 0 {
			return errors.New("entry must be greater than zero")
		}

		switch entry.Direction {
		case "debit":
			debit += entry.Amount
		case "credit":
			credit += entry.Amount
		default:
			return errors.New("invalid direction")
		}
	}

	if debit != credit {
		return errors.New("entries are unbalanced")
	}

	return nil
}
