package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	r "github.com/totorialman/go-test-task-2026/gw-exchanger/internal/errors/rate"
)

type Storage struct {
	db *pgxpool.Pool
}

func NewStorage(db *pgxpool.Pool) *Storage {
	return &Storage{db: db}
}

func (s *Storage) GetRate(ctx context.Context, from, to string) (float32, error) {
	queryGetRate := `
		SELECT rate
		FROM rates
		WHERE from_currency = $1 AND to_currency = $2;
	`
	var rate float32
	err := s.db.QueryRow(ctx, queryGetRate, from, to).Scan(&rate)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, r.ErrRateNotFound
	}
	if err != nil {
		return 0, err
	}

	return rate, nil
}

func (s *Storage) GetAllRates(ctx context.Context) (map[string]float32, error) {
	queryGetAllRates := `
		SELECT to_currency, rate
		FROM rates
		WHERE from_currency = 'RUB';
	`

	rows, err := s.db.Query(ctx, queryGetAllRates)
	if err != nil {
		return map[string]float32{}, err
	}
	defer rows.Close()

	rates := make(map[string]float32)

	for rows.Next() {
		var currency string
		var rate float32

		if err := rows.Scan(&currency, &rate); err != nil {
			return map[string]float32{}, err
		}

		rates[currency] = rate
	}

	
	return rates, nil
}
