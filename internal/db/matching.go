package db

import (
	"context"
	"fmt"
	"math/rand"
	"secret-santa/internal/models"
	"time"
)

func (db *Database) MatchMembers(ctx context.Context, eventID string) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Get all members with status JOINED
	query := `SELECT user_id FROM memberships WHERE event_id = $1 AND status = $2`
	rows, err := tx.Query(ctx, query, eventID, models.MemberJoined)
	if err != nil {
		return err
	}
	defer rows.Close()

	var userIDs []string
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return err
		}
		userIDs = append(userIDs, uid)
	}

	if len(userIDs) < 2 {
		return fmt.Errorf("need at least 2 members to match")
	}

	// 2. Shuffle
	rand.New(rand.NewSource(time.Now().UnixNano()))
	rand.Shuffle(len(userIDs), func(i, j int) {
		userIDs[i], userIDs[j] = userIDs[j], userIDs[i]
	})

	// 3. Update targets: i -> (i+1)%n
	updateQuery := `
		UPDATE memberships 
		SET target_user_id = $1 
		WHERE event_id = $2 AND user_id = $3
	`
	for i, uid := range userIDs {
		targetID := userIDs[(i+1)%len(userIDs)]
		_, err := tx.Exec(ctx, updateQuery, targetID, eventID, uid)
		if err != nil {
			return err
		}
	}

	// 4. Update Event Status
	statusQuery := `UPDATE events SET status = $1 WHERE id = $2`
	_, err = tx.Exec(ctx, statusQuery, models.StatusMatched, eventID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (db *Database) UpdateEventStatus(ctx context.Context, eventID string, status models.EventStatus) error {
	query := `UPDATE events SET status = $1 WHERE id = $2`
	_, err := db.Pool.Exec(ctx, query, status, eventID)
	return err
}
