-- +goose Up
CREATE TABLE IF NOT EXISTS rates (
    id SERIAL PRIMARY KEY,
    from_currency VARCHAR(3) NOT NULL,
    to_currency VARCHAR(3) NOT NULL,
    rate REAL NOT NULL,
    
    UNIQUE (from_currency, to_currency)
);

INSERT INTO rates (from_currency, to_currency, rate) VALUES
('USD', 'USD', 1.0),
('EUR', 'EUR', 1.0),
('RUB', 'RUB', 1.0),
('USD', 'EUR', 0.86),
('USD', 'RUB', 79.16),
('EUR', 'USD', 1.16),
('EUR', 'RUB', 79.01),
('RUB', 'USD', 0.013),
('RUB', 'EUR', 0.011)
ON CONFLICT (from_currency, to_currency) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS rates
