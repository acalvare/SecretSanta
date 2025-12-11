package db_test

import (
	"context"
	"secret-santa/internal/db"
	"secret-santa/internal/models"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestMatchMembers(t *testing.T) {
	repo := db.NewInMemoryRepository()
	ctx := context.Background()

	// 1. Create Owner
	owner := &models.User{GoogleID: "g_owner", Name: "Owner"}
	repo.CreateOrUpdateUser(ctx, owner)
	
	// Create Event with Owner ID
	event, _ := repo.CreateEvent(ctx, owner.ID, "Test Event")
	eventID := event.ID

	// Add members
	users := []string{"u1", "u2", "u3", "u4", "u5"}
	
	for _, uid := range users {
		u := &models.User{GoogleID: "g_"+uid, Name: uid}
		repo.CreateOrUpdateUser(ctx, u)
		repo.AddMember(ctx, eventID, u.ID)
	}

	// Match
	err := repo.MatchMembers(ctx, eventID)
	assert.NoError(t, err)

	// Verify
	members, _ := repo.GetMembers(ctx, eventID)
	// Owner + 5 users = 6 members
	assert.Equal(t, 6, len(members))

	targetCounts := make(map[string]int)
	
	for _, m := range members {
		assert.NotNil(t, m.TargetUserID)
		assert.NotEqual(t, m.UserID, *m.TargetUserID, "User should not target themselves")
		targetCounts[*m.TargetUserID]++
	}

	// Everyone should be targeted exactly once
	for _, count := range targetCounts {
		assert.Equal(t, 1, count)
	}
}

func TestMatchMembers_Insufficient(t *testing.T) {
	repo := db.NewInMemoryRepository()
	ctx := context.Background()
	owner := &models.User{GoogleID: "g_owner", Name: "Owner"}
	repo.CreateOrUpdateUser(ctx, owner)

	event, _ := repo.CreateEvent(ctx, owner.ID, "Test Event")
	
	err := repo.MatchMembers(ctx, event.ID)
	assert.Error(t, err) // Only owner, need 2
}
