CREATE TABLE
    accounts (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        name TEXT NOT NULL UNIQUE,
        type TEXT NOT NULL CHECK (
            type IN (
                'asset',
                'liability',
                'equity',
                'income',
                'expense'
            )
        )
    );

CREATE TABLE
    transactions (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        description TEXT NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now ()
    );

CREATE TABLE
    entries (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        transaction_id BIGINT NOT NULL REFERENCES transactions (id),
        account_id BIGINT NOT NULL REFERENCES accounts (id),
        direction TEXT NOT NULL CHECK (direction IN ('debit', 'credit')),
        amount BIGINT NOT NULL CHECK (amount > 0)
    );

CREATE TABLE
    outbox (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        event_type TEXT NOT NULL,
        payload JSONB NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT now (),
        published_at TIMESTAMPTZ
    );

INSERT INTO
    accounts (name, type)
VALUES
    ('Bank', 'asset'),
    ('Zakat Fund', 'equity');