package db

import (
	"context"
	"fmt"
	"secret-santa/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
)

func (db *Database) CreateOrUpdateUser(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (google_id, email, name, avatar_url)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (google_id) DO UPDATE SET
			email = EXCLUDED.email,
			name = EXCLUDED.name,
			avatar_url = EXCLUDED.avatar_url
		RETURNING id, address, created_at
	`
	var addr pgtype.Text
	err := db.Pool.QueryRow(ctx, query, user.GoogleID, user.Email, user.Name, user.AvatarURL).Scan(
		&user.ID, &addr, &user.CreatedAt,
	)
	if addr.Valid {
		user.Address = addr.String
	}
	if err != nil {
		return fmt.Errorf("failed to create or update user: %w", err)
	}
	return nil
}

func (db *Database) GetUser(ctx context.Context, id string) (*models.User, error) {
	user := &models.User{}
	query := `SELECT id, google_id, email, name, address, avatar_url, created_at FROM users WHERE id = $1`
	var addr pgtype.Text
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.GoogleID, &user.Email, &user.Name, &addr, &user.AvatarURL, &user.CreatedAt,
	)
	if addr.Valid {
		user.Address = addr.String
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

func (db *Database) UpdateAddress(ctx context.Context, userID, address string) error {
	query := `UPDATE users SET address = $1 WHERE id = $2`
	_, err := db.Pool.Exec(ctx, query, address, userID)
	if err != nil {
		return fmt.Errorf("failed to update address: %w", err)
	}
	return nil
}
