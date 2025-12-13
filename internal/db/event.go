package db

import (
	"context"
	"fmt"
	"secret-santa/internal/models"
)

func (db *Database) CreateEvent(ctx context.Context, ownerID, name string) (*models.Event, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	event := &models.Event{
		OwnerID: ownerID,
		Name:    name,
		Status:  models.StatusDraft,
		JoinCode: generateJoinCode(),
	}

	query := `
		INSERT INTO events (owner_id, name, status, join_code)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`
	err = tx.QueryRow(ctx, query, ownerID, name, models.StatusDraft, event.JoinCode).Scan(&event.ID, &event.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	// Add owner as a member automatically
	memberQuery := `
		INSERT INTO memberships (event_id, user_id, status)
		VALUES ($1, $2, $3)
	`
	_, err = tx.Exec(ctx, memberQuery, event.ID, ownerID, models.MemberJoined)
	if err != nil {
		return nil, fmt.Errorf("failed to add owner membership: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return event, nil
}

func (db *Database) GetEventsForUser(ctx context.Context, userID string) ([]*models.Event, error) {
	query := `
		SELECT e.id, e.owner_id, e.name, e.status, e.join_code, e.created_at
		FROM events e
		JOIN memberships m ON e.id = m.event_id
		WHERE m.user_id = $1
		ORDER BY e.created_at DESC
	`
	rows, err := db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.Event
	for rows.Next() {
		e := &models.Event{}
		if err := rows.Scan(&e.ID, &e.OwnerID, &e.Name, &e.Status, &e.JoinCode, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

func (db *Database) GetEvent(ctx context.Context, eventID string) (*models.Event, error) {
	e := &models.Event{}
	query := `SELECT id, owner_id, name, status, join_code, created_at FROM events WHERE id = $1`
	err := db.Pool.QueryRow(ctx, query, eventID).Scan(&e.ID, &e.OwnerID, &e.Name, &e.Status, &e.JoinCode, &e.CreatedAt)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (db *Database) GetEventByJoinCode(ctx context.Context, joinCode string) (*models.Event, error) {
	e := &models.Event{}
	query := `SELECT id, owner_id, name, status, join_code, created_at FROM events WHERE join_code = $1`
	err := db.Pool.QueryRow(ctx, query, joinCode).Scan(&e.ID, &e.OwnerID, &e.Name, &e.Status, &e.JoinCode, &e.CreatedAt)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (db *Database) AddMember(ctx context.Context, eventID, userID string) error {
	query := `
		INSERT INTO memberships (event_id, user_id, status)
		VALUES ($1, $2, $3)
		ON CONFLICT (event_id, user_id) DO NOTHING
	`
	_, err := db.Pool.Exec(ctx, query, eventID, userID, models.MemberJoined)
	if err != nil {
		return fmt.Errorf("failed to join event: %w", err)
	}
	return nil
}

func (db *Database) UpdateGift(ctx context.Context, eventID, userID string, imageURL, videoURL, comment, title *string) error {
	query := `
		UPDATE memberships
		SET gift_image_url = $1, gift_video_url = $2, gift_comment = $3, gift_title = $4
		WHERE event_id = $5 AND user_id = $6
	`
	_, err := db.Pool.Exec(ctx, query, imageURL, videoURL, comment, title, eventID, userID)
	if err != nil {
		return fmt.Errorf("failed to update gift: %w", err)
	}
	return nil
}

func (db *Database) GetMembers(ctx context.Context, eventID string) ([]models.Membership, error) {
	query := `
		SELECT m.event_id, m.user_id, m.status, m.target_user_id, m.gift_image_url, m.gift_video_url, m.gift_comment, m.gift_title,
			   u.id, u.name, u.avatar_url, u.address,
			   u2.id, u2.name, u2.avatar_url, u2.address
		FROM memberships m
		JOIN users u ON m.user_id = u.id
		LEFT JOIN users u2 ON m.target_user_id = u2.id
		WHERE m.event_id = $1
	`
	rows, err := db.Pool.Query(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.Membership
	for rows.Next() {
		var m models.Membership
		m.User = &models.User{}
		// We'll scan target user info into temporary vars or struct
		var tUserKey, tUserName, tUserAvatar, tUserAddress *string
		var userAddress *string

		if err := rows.Scan(
			&m.EventID, &m.UserID, &m.Status, &m.TargetUserID, &m.GiftImageURL, &m.GiftVideoURL, &m.GiftComment, &m.GiftTitle,
			&m.User.ID, &m.User.Name, &m.User.AvatarURL, &userAddress,
			&tUserKey, &tUserName, &tUserAvatar, &tUserAddress,
		); err != nil {
			return nil, err
		}
		
		if userAddress != nil {
			m.User.Address = *userAddress
		}

		if tUserKey != nil {
			m.TargetUser = &models.User{
				ID: *tUserKey,
				Name: *tUserName,
			}
			if tUserAvatar != nil {
				m.TargetUser.AvatarURL = *tUserAvatar
			}
			if tUserAddress != nil {
				m.TargetUser.Address = *tUserAddress
			}
		}

		members = append(members, m)
	}
	return members, nil
}

func (db *Database) CheckMembership(ctx context.Context, eventID, userID string) (bool, error) {
	query := `SELECT count(*) FROM memberships WHERE event_id = $1 AND user_id = $2`
	var count int
	if err := db.Pool.QueryRow(ctx, query, eventID, userID).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}
