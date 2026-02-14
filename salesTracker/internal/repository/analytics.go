package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Egor-Pomidor-pdf/SalesTracker/salestracker/internal/models"
	"github.com/wb-go/wbf/dbpg"
)

type analyticsRepository struct {
	db *dbpg.DB
}

func NewAnalyticsRepository(db *dbpg.DB) AnalyticsRepository {
	return &analyticsRepository{db: db}
}

func (r *analyticsRepository) GetSum(ctx context.Context, userID string, from, to string) (string, error) {
	query := `
		SELECT COALESCE(SUM(amount), 0)::numeric(18,2)::text
		FROM transactions
		WHERE user_id = $1 AND occurred_at >= $2 AND occurred_at <= $3 AND deleted_at IS NULL
	`

	var sum string
	err := r.db.QueryRowContext(ctx, query, userID, from, to).Scan(&sum)
	if err != nil {
		return "", fmt.Errorf("failed to get sum: %w", err)
	}

	return sum, nil
}

func (r *analyticsRepository) GetAvg(ctx context.Context, userID string, from, to string) (string, error) {
	query := `
		SELECT COALESCE(AVG(amount), 0)::numeric(18,2)::text
		FROM transactions
		WHERE user_id = $1 AND occurred_at >= $2 AND occurred_at <= $3 AND deleted_at IS NULL
	`

	var avg string
	err := r.db.QueryRowContext(ctx, query, userID, from, to).Scan(&avg)
	if err != nil {
		return "", fmt.Errorf("failed to get avg: %w", err)
	}

	return avg, nil
}

func (r *analyticsRepository) GetCount(ctx context.Context, userID string, from, to string) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM transactions
		WHERE user_id = $1 AND occurred_at >= $2 AND occurred_at <= $3 AND deleted_at IS NULL
	`

	var count int64
	err := r.db.QueryRowContext(ctx, query, userID, from, to).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get count: %w", err)
	}

	return count, nil
}

func (r *analyticsRepository) GetMedian(ctx context.Context, userID string, from, to string) (string, error) {
	query := `
		SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount)::numeric(18,2)::text
		FROM transactions
		WHERE user_id = $1 AND occurred_at >= $2 AND occurred_at <= $3 AND deleted_at IS NULL
	`

	var median string
	err := r.db.QueryRowContext(ctx, query, userID, from, to).Scan(&median)
	if err != nil {
		return "", fmt.Errorf("failed to get median: %w", err)
	}

	return median, nil
}

func (r *analyticsRepository) GetPercentile90(ctx context.Context, userID string, from, to string) (string, error) {
	query := `
		SELECT PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount)::numeric(18,2)::text
		FROM transactions
		WHERE user_id = $1 AND occurred_at >= $2 AND occurred_at <= $3 AND deleted_at IS NULL
	`

	var p90 string
	err := r.db.QueryRowContext(ctx, query, userID, from, to).Scan(&p90)
	if err != nil {
		return "", fmt.Errorf("failed to get percentile 90: %w", err)
	}

	return p90, nil
}

func (r *analyticsRepository) GetGrouped(ctx context.Context, userID string, from, to, groupBy string) ([]*models.AnalyticsBucket, error) {
	period := "day"
	switch groupBy {
	case "day", "week", "month":
		period = groupBy
	default:
		period = "day"
	}

	query := fmt.Sprintf(`
		SELECT
			date_trunc('%s', occurred_at) AS bucket,
			COALESCE(SUM(amount), 0)::numeric(18,2)::text AS sum,
			COALESCE(AVG(amount), 0)::numeric(18,2)::text AS avg,
			COUNT(*) AS count,
			PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount)::numeric(18,2)::text AS median,
			PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount)::numeric(18,2)::text AS percentile_90
		FROM transactions
		WHERE user_id = $1 AND occurred_at >= $2 AND occurred_at <= $3 AND deleted_at IS NULL
		GROUP BY bucket
		ORDER BY bucket
	`, period)

	rows, err := r.db.QueryContext(ctx, query, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get grouped analytics: %w", err)
	}
	defer rows.Close()

	var res []*models.AnalyticsBucket
	for rows.Next() {
		var bucket time.Time
		var sum, avg, median, p90 string
		var count int64
		if err := rows.Scan(&bucket, &sum, &avg, &count, &median, &p90); err != nil {
			return nil, fmt.Errorf("failed to scan grouped analytics: %w", err)
		}
		res = append(res, &models.AnalyticsBucket{
			Bucket:       bucket,
			Sum:          sum,
			Avg:          avg,
			Count:        count,
			Median:       median,
			Percentile90: p90,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("grouped analytics rows error: %w", err)
	}

	return res, nil
}
