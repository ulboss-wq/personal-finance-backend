CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    title TEXT,
    amount DOUBLE PRECISION,
    type TEXT,
    description TEXT
);