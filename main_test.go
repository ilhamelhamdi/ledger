package main

import "testing"

func TestValidateRejectsUnbalanced(t *testing.T) {
	fixture := Transaction{
		Description: "Test unbalanced",
		Entries: []Entry{
			{AccountID: 1,
				Direction: "debit",
				Amount:    100000},
			{AccountID: 2,
				Direction: "credit",
				Amount:    90000},
		},
	}

	err := validate(fixture)

	if err == nil {
		t.Fatal("expected an error")
	}
}
