package db

import (
	"context"
)

func (db *Database) CastPresentVote(ctx context.Context, eventID, voterID, nomineeID string) error {
	query := `
		INSERT INTO votes_present (event_id, voter_id, nominee_membership_user_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (event_id, voter_id) DO UPDATE
		SET nominee_membership_user_id = EXCLUDED.nominee_membership_user_id
	`
	_, err := db.Pool.Exec(ctx, query, eventID, voterID, nomineeID)
	return err
}

func (db *Database) CastGuess(ctx context.Context, eventID, guesserID, subjectID, predictedSantaID string) error {
	query := `
		INSERT INTO votes_guess (event_id, guesser_id, subject_user_id, predicted_santa_id)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (event_id, guesser_id, subject_user_id) DO UPDATE
		SET predicted_santa_id = EXCLUDED.predicted_santa_id
	`
	_, err := db.Pool.Exec(ctx, query, eventID, guesserID, subjectID, predictedSantaID)
	return err
}

type EventResults struct {
	BestPresentWinner *WinnerInfo        `json:"best_present_winner"`
	BestGuesser       *GuesserWinnerInfo `json:"best_guesser"`
	AllGifts          []GiftResult       `json:"all_gifts"`
}

type GiftResult struct {
	GiftTitle    string `json:"gift_title"`
	ReceiverName string `json:"receiver_name"`
	SenderName   string `json:"sender_name"`
	VoteCount    int    `json:"vote_count"`
}

type WinnerInfo struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Votes  int    `json:"votes"`
}

type GuesserWinnerInfo struct {
	UserID         string `json:"user_id"`
	Name           string `json:"name"`
	CorrectGuesses int    `json:"correct_guesses"`
}

func (db *Database) GetResults(ctx context.Context, eventID string) (*EventResults, error) {
	res := &EventResults{}

	// 1. Tally Best Present (Winner)
	promptQuery := `
		SELECT u.id, u.name, COUNT(*) as c
		FROM votes_present v
		JOIN users u ON v.nominee_membership_user_id = u.id
		WHERE v.event_id = $1
		GROUP BY u.id, u.name
		ORDER BY c DESC
		LIMIT 1
	`
	var winner WinnerInfo
	err := db.Pool.QueryRow(ctx, promptQuery, eventID).Scan(&winner.UserID, &winner.Name, &winner.Votes)
	if err == nil {
		res.BestPresentWinner = &winner
	}

	// 2. Tally Guesses (Winner)
	guessQuery := `
		SELECT u.id, u.name, COUNT(*) as correct_count
		FROM votes_guess g
		JOIN users u ON g.guesser_id = u.id
		JOIN memberships m ON m.event_id = g.event_id AND m.user_id = g.predicted_santa_id
		WHERE g.event_id = $1 AND m.target_user_id = g.subject_user_id
		GROUP BY u.id, u.name
		ORDER BY correct_count DESC
		LIMIT 1
	`
	var guessWinner GuesserWinnerInfo
	err = db.Pool.QueryRow(ctx, guessQuery, eventID).Scan(&guessWinner.UserID, &guessWinner.Name, &guessWinner.CorrectGuesses)
	if err == nil {
		res.BestGuesser = &guessWinner
	}

	// 3. All Gifts Details
	detailsQuery := `
		SELECT
			COALESCE(m_recv.gift_title, ''),
			u_recv.name,
			COALESCE(u_sender.name, 'Unknown'),
			COUNT(v.event_id) as vote_count
		FROM memberships m_recv
		JOIN users u_recv ON m_recv.user_id = u_recv.id
		LEFT JOIN memberships m_sender ON m_sender.event_id = m_recv.event_id AND m_sender.target_user_id = m_recv.user_id
		LEFT JOIN users u_sender ON m_sender.user_id = u_sender.id
		LEFT JOIN votes_present v ON v.event_id = m_recv.event_id AND v.nominee_membership_user_id = m_recv.user_id
		WHERE m_recv.event_id = $1
		GROUP BY m_recv.user_id, m_recv.gift_title, u_recv.name, u_sender.name
		ORDER BY vote_count DESC
	`
	rows, err := db.Pool.Query(ctx, detailsQuery, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var gifts []GiftResult
	for rows.Next() {
		var g GiftResult
		if err := rows.Scan(&g.GiftTitle, &g.ReceiverName, &g.SenderName, &g.VoteCount); err != nil {
			continue
		}
		gifts = append(gifts, g)
	}
	res.AllGifts = gifts

	return res, nil
}
