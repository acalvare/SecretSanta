package db

import (
	"context"
	"secret-santa/internal/models"
)

type Repository interface {
	// User
	CreateOrUpdateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, id string) (*models.User, error)
	UpdateAddress(ctx context.Context, userID, address string) error

	// Event
	CreateEvent(ctx context.Context, ownerID, name string) (*models.Event, error)
	GetEventsForUser(ctx context.Context, userID string) ([]*models.Event, error)
	GetEvent(ctx context.Context, eventID string) (*models.Event, error)
	GetEventByJoinCode(ctx context.Context, joinCode string) (*models.Event, error)
	AddMember(ctx context.Context, eventID, userID string) error
	GetMembers(ctx context.Context, eventID string) ([]models.Membership, error)
	UpdateGift(ctx context.Context, eventID, userID string, imageURL, videoURL, comment, title *string) error
	UpdateEventStatus(ctx context.Context, eventID string, status models.EventStatus) error

	// Matching
	MatchMembers(ctx context.Context, eventID string) error

	// Voting
	CastPresentVote(ctx context.Context, eventID, voterID, nomineeID string) error
	CastGuess(ctx context.Context, eventID, guesserID, subjectID, predictedSantaID string) error
	GetResults(ctx context.Context, eventID string) (*EventResults, error)

	// Utils
	CheckMembership(ctx context.Context, eventID, userID string) (bool, error)
}
