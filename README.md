# ledger

Double-entry ledger API written in Go, using PostgreSQL.

You post a transaction with its debit and credit entries. If they don't add up to the same amount, it gets rejected. If they do, the entries and an outbox event are saved in the same database transaction.

I'm still building this. Nothing works yet.
