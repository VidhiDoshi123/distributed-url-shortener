package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
)

// URLRepository implements domain.URLRepository interface for Postgres.
type URLRepository struct {
	db *sql.DB
}

// NewURLRepository returns a new URLRepository.
func NewURLRepository(db *sql.DB) *URLRepository {
	return &URLRepository{db: db}
}

// Create inserts a new URL record into PostgreSQL.
func (r *URLRepository) Create(ctx context.Context, u *domain.URL) error {
	query := `
		INSERT INTO urls (long_url, short_key, alias, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	var alias *string
	if u.Alias != "" {
		alias = &u.Alias
	}

	err := r.db.QueryRowContext(ctx, query, u.LongURL, u.ShortKey, alias, u.CreatedAt, u.ExpiresAt).Scan(&u.ID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			if pqErr.Code == "23505" { // unique_violation
				return domain.ErrAliasConflict
			}
		}
		return fmt.Errorf("failed to insert url record: %w", err)
	}
	return nil
}

// GetByShortKey retrieves a URL by its short key.
func (r *URLRepository) GetByShortKey(ctx context.Context, shortKey string) (*domain.URL, error) {
	query := `
		SELECT id, long_url, short_key, COALESCE(alias, ''), created_at, expires_at
		FROM urls
		WHERE short_key = $1`

	u := &domain.URL{}
	err := r.db.QueryRowContext(ctx, query, shortKey).Scan(&u.ID, &u.LongURL, &u.ShortKey, &u.Alias, &u.CreatedAt, &u.ExpiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrURLNotFound
		}
		return nil, fmt.Errorf("failed to fetch url by short key: %w", err)
	}
	return u, nil
}

// GetByAlias retrieves a URL by its custom alias.
func (r *URLRepository) GetByAlias(ctx context.Context, alias string) (*domain.URL, error) {
	query := `
		SELECT id, long_url, short_key, COALESCE(alias, ''), created_at, expires_at
		FROM urls
		WHERE alias = $1`

	u := &domain.URL{}
	err := r.db.QueryRowContext(ctx, query, alias).Scan(&u.ID, &u.LongURL, &u.ShortKey, &u.Alias, &u.CreatedAt, &u.ExpiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrURLNotFound
		}
		return nil, fmt.Errorf("failed to fetch url by alias: %w", err)
	}
	return u, nil
}

// SaveClick records a redirection click event.
func (r *URLRepository) SaveClick(ctx context.Context, click *domain.Click) error {
	query := `
		INSERT INTO clicks (short_key, clicked_at, ip, user_agent, referer)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	err := r.db.QueryRowContext(ctx, query, click.ShortKey, click.ClickedAt, click.IP, click.UserAgent, click.Referer).Scan(&click.ID)
	if err != nil {
		return fmt.Errorf("failed to log click: %w", err)
	}
	return nil
}

// GetAnalytics counts total clicks and returns the recent click history.
func (r *URLRepository) GetAnalytics(ctx context.Context, shortKey string) (int64, []*domain.Click, error) {
	// Verify that the short key exists first
	existsQuery := `SELECT EXISTS(SELECT 1 FROM urls WHERE short_key = $1 OR alias = $1)`
	var exists bool
	if err := r.db.QueryRowContext(ctx, existsQuery, shortKey).Scan(&exists); err != nil {
		return 0, nil, fmt.Errorf("failed to check url existence: %w", err)
	}
	if !exists {
		return 0, nil, domain.ErrURLNotFound
	}

	countQuery := `SELECT COUNT(*) FROM clicks WHERE short_key = $1`
	var count int64
	if err := r.db.QueryRowContext(ctx, countQuery, shortKey).Scan(&count); err != nil {
		return 0, nil, fmt.Errorf("failed to count clicks: %w", err)
	}

	clicksQuery := `
		SELECT id, short_key, clicked_at, COALESCE(ip, ''), COALESCE(user_agent, ''), COALESCE(referer, '')
		FROM clicks
		WHERE short_key = $1
		ORDER BY clicked_at DESC
		LIMIT 100`

	rows, err := r.db.QueryContext(ctx, clicksQuery, shortKey)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to query clicks: %w", err)
	}
	defer rows.Close()

	var clicks []*domain.Click
	for rows.Next() {
		c := &domain.Click{}
		err := rows.Scan(&c.ID, &c.ShortKey, &c.ClickedAt, &c.IP, &c.UserAgent, &c.Referer)
		if err != nil {
			return 0, nil, fmt.Errorf("failed to scan click record: %w", err)
		}
		clicks = append(clicks, c)
	}

	return count, clicks, nil
}
