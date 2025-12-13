package db

import (
	"context"
	"fmt"
	"math/rand"
	"secret-santa/internal/models"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type InMemoryRepository struct {
	mu           sync.RWMutex
	Users        map[string]*models.User
	Events       map[string]*models.Event
	Memberships  map[string][]models.Membership // Key: eventID
	VotesPresent map[string][]votePresent       // Key: eventID
	VotesGuess   map[string][]voteGuess         // Key: eventID
}

type votePresent struct {
	VoterID   string
	NomineeID string
}

type voteGuess struct {
	GuesserID        string
	SubjectID        string
	PredictedSantaID string
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		Users:        make(map[string]*models.User),
		Events:       make(map[string]*models.Event),
		Memberships:  make(map[string][]models.Membership),
		VotesPresent: make(map[string][]votePresent),
		VotesGuess:   make(map[string][]voteGuess),
	}
}

// User Methods

func (repo *InMemoryRepository) CreateOrUpdateUser(ctx context.Context, user *models.User) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	// Check for existing by GoogleID
	var existing *models.User
	for _, u := range repo.Users {
		if u.GoogleID == user.GoogleID {
			existing = u
			break
		}
	}

	if existing != nil {
		existing.Email = user.Email
		existing.Name = user.Name
		existing.AvatarURL = user.AvatarURL
		*user = *existing
		return nil
	}

	user.ID = uuid.NewString()
	user.CreatedAt = time.Now()
	repo.Users[user.ID] = user
	return nil
}

func (repo *InMemoryRepository) GetUser(ctx context.Context, id string) (*models.User, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	u, ok := repo.Users[id]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	return u, nil
}

func (repo *InMemoryRepository) UpdateAddress(ctx context.Context, userID, address string) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	u, ok := repo.Users[userID]
	if !ok {
		return fmt.Errorf("user not found")
	}
	u.Address = address
	return nil
}

// Event Methods

func (repo *InMemoryRepository) CreateEvent(ctx context.Context, ownerID, name string) (*models.Event, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	event := &models.Event{
		ID:        uuid.NewString(),
		OwnerID:   ownerID,
		Name:      name,
		Status:    models.StatusDraft,
		JoinCode:  generateJoinCode(),
		CreatedAt: time.Now(),
	}

	repo.Events[event.ID] = event

	// Add owner
	repo.Memberships[event.ID] = append(repo.Memberships[event.ID], models.Membership{
		EventID: event.ID,
		UserID:  ownerID,
		Status:  models.MemberJoined,
	})

	return event, nil
}

func (repo *InMemoryRepository) GetEventsForUser(ctx context.Context, userID string) ([]*models.Event, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	var result []*models.Event
	for _, eventID := range repo.getEventIDsForUser(userID) {
		if e, ok := repo.Events[eventID]; ok {
			result = append(result, e)
		}
	}
	// Sort desc
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result, nil
}

func (repo *InMemoryRepository) getEventIDsForUser(userID string) []string {
	var ids []string
	for eventID, members := range repo.Memberships {
		for _, m := range members {
			if m.UserID == userID {
				ids = append(ids, eventID)
				break
			}
		}
	}
	return ids
}

func (repo *InMemoryRepository) GetEvent(ctx context.Context, eventID string) (*models.Event, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()
	e, ok := repo.Events[eventID]
	if !ok {
		return nil, fmt.Errorf("event not found")
	}
	return e, nil
}

func (repo *InMemoryRepository) GetEventByJoinCode(ctx context.Context, joinCode string) (*models.Event, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()
	for _, e := range repo.Events {
		if e.JoinCode == joinCode {
			return e, nil
		}
	}
	return nil, fmt.Errorf("event not found")
}

func (repo *InMemoryRepository) AddMember(ctx context.Context, eventID, userID string) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	members := repo.Memberships[eventID]
	for _, m := range members {
		if m.UserID == userID {
			return nil // Already joined logic (ON CONFLICT DO NOTHING)
		}
	}

	repo.Memberships[eventID] = append(members, models.Membership{
		EventID: eventID,
		UserID:  userID,
		Status:  models.MemberJoined,
	})
	return nil
}

func (repo *InMemoryRepository) GetMembers(ctx context.Context, eventID string) ([]models.Membership, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	members := repo.Memberships[eventID]
	var result []models.Membership

	for _, m := range members {
		// Populate User info
		u := repo.Users[m.UserID]
		m.User = &models.User{ID: u.ID, Name: u.Name, AvatarURL: u.AvatarURL, Address: u.Address}

		// Populate Target info
		if m.TargetUserID != nil {
			t := repo.Users[*m.TargetUserID]
			m.TargetUser = &models.User{ID: t.ID, Name: t.Name, AvatarURL: t.AvatarURL, Address: t.Address}
		}
		result = append(result, m)
	}
	return result, nil
}

func (repo *InMemoryRepository) UpdateGift(ctx context.Context, eventID, userID string, imageURL, videoURL, comment, title *string) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	members := repo.Memberships[eventID]
	for i, m := range members {
		if m.UserID == userID {
			members[i].GiftImageURL = imageURL
			members[i].GiftVideoURL = videoURL
			members[i].GiftComment = comment
			members[i].GiftTitle = title
			repo.Memberships[eventID] = members
			return nil
		}
	}
	return fmt.Errorf("member not found")
}

func (repo *InMemoryRepository) UpdateEventStatus(ctx context.Context, eventID string, status models.EventStatus) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	e, ok := repo.Events[eventID]
	if !ok {
		return fmt.Errorf("event not found")
	}
	e.Status = status
	return nil
}

// Matching

func (repo *InMemoryRepository) MatchMembers(ctx context.Context, eventID string) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	// Logic from postgres:
	// 1. Get joined
	members := repo.Memberships[eventID]
	var joinedIndices []int
	for i, m := range members {
		if m.Status == models.MemberJoined {
			joinedIndices = append(joinedIndices, i)
		}
	}

	if len(joinedIndices) < 2 {
		return fmt.Errorf("need at least 2 members to match")
	}

	// 2. Shuffle
	rand.New(rand.NewSource(time.Now().UnixNano()))
	rand.Shuffle(len(joinedIndices), func(i, j int) {
		joinedIndices[i], joinedIndices[j] = joinedIndices[j], joinedIndices[i]
	})

	// 3. Assign
	// User at joinedIndices[i] gets User at joinedIndices[(i+1)%n]
	for i, idx := range joinedIndices {
		targetIdx := joinedIndices[(i+1)%len(joinedIndices)]
		targetUserID := members[targetIdx].UserID
		members[idx].TargetUserID = &targetUserID
	}
	
	repo.Memberships[eventID] = members

	// 4. Update status
	if e, ok := repo.Events[eventID]; ok {
		e.Status = models.StatusMatched
	}

	return nil
}

// Voting

func (repo *InMemoryRepository) CastPresentVote(ctx context.Context, eventID, voterID, nomineeID string) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	// Validation: Nominee must be in event
	members, ok := repo.Memberships[eventID]
	if !ok {
		return fmt.Errorf("event not found")
	}
	
	isMember := false
	for _, m := range members {
		if m.UserID == nomineeID {
			isMember = true
			break
		}
	}
	if !isMember {
		return fmt.Errorf("nominee is not a member of this event")
	}

	votes := repo.VotesPresent[eventID]
	// Upsert logic
	found := false
	for i, v := range votes {
		if v.VoterID == voterID {
			votes[i].NomineeID = nomineeID
			found = true
			break
		}
	}
	if !found {
		votes = append(votes, votePresent{VoterID: voterID, NomineeID: nomineeID})
	}
	repo.VotesPresent[eventID] = votes
	return nil
}

func (repo *InMemoryRepository) CastGuess(ctx context.Context, eventID, guesserID, subjectID, predictedSantaID string) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	guesses := repo.VotesGuess[eventID]
	// Upsert logic
	found := false
	for i, g := range guesses {
		if g.GuesserID == guesserID && g.SubjectID == subjectID {
			guesses[i].PredictedSantaID = predictedSantaID
			found = true
			break
		}
	}
	if !found {
		guesses = append(guesses, voteGuess{GuesserID: guesserID, SubjectID: subjectID, PredictedSantaID: predictedSantaID})
	}
	repo.VotesGuess[eventID] = guesses
	return nil
}

func (repo *InMemoryRepository) GetResults(ctx context.Context, eventID string) (*EventResults, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	res := &EventResults{}

	// Tally present votes
	presenceCounts := make(map[string]int)
	for _, v := range repo.VotesPresent[eventID] {
		presenceCounts[v.NomineeID]++
	}
	var bestPresent UserScore
	for uid, score := range presenceCounts {
		if score > bestPresent.Score {
			bestPresent = UserScore{UserID: uid, Score: score}
		}
	}
	if bestPresent.UserID != "" {
		u := repo.Users[bestPresent.UserID]
		res.BestPresentWinner = &WinnerInfo{UserID: u.ID, Name: u.Name, Votes: bestPresent.Score}
	}

	// Tally guesses
	// Need to check correctness: Santa of Subject == Predicted?
	// Get santas map: Subject -> Santa
	santas := make(map[string]string)
	for _, m := range repo.Memberships[eventID] {
		if m.TargetUserID != nil {
			// m.UserID is the Santa for m.TargetUserID
			santas[*m.TargetUserID] = m.UserID
		}
	}

	guesserCounts := make(map[string]int)
	for _, g := range repo.VotesGuess[eventID] {
		actualSanta, ok := santas[g.SubjectID]
		if ok && actualSanta == g.PredictedSantaID {
			guesserCounts[g.GuesserID]++
		}
	}

	var bestGuesser UserScore
	for uid, score := range guesserCounts {
		if score > bestGuesser.Score {
			bestGuesser = UserScore{UserID: uid, Score: score}
		}
	}
	if bestGuesser.UserID != "" {
		u := repo.Users[bestGuesser.UserID]
		res.BestGuesser = &GuesserWinnerInfo{UserID: u.ID, Name: u.Name, CorrectGuesses: bestGuesser.Score}
	}


	// 3. All Gifts Details
	var allGifts []GiftResult
	members := repo.Memberships[eventID]
	
	for _, mRecv := range members {
		// Receiver Name
		recvUser := repo.Users[mRecv.UserID]
		
		// Sender Name
		var senderName string = "Unknown"
		for _, mSender := range members {
			if mSender.TargetUserID != nil && *mSender.TargetUserID == mRecv.UserID {
				if sUser, ok := repo.Users[mSender.UserID]; ok {
					senderName = sUser.Name
				}
				break
			}
		}

		// Gift Title
		title := ""
		if mRecv.GiftTitle != nil {
			title = *mRecv.GiftTitle
		}

		allGifts = append(allGifts, GiftResult{
			GiftTitle:    title,
			ReceiverName: recvUser.Name,
			SenderName:   senderName,
			VoteCount:    presenceCounts[mRecv.UserID],
		})
	}
	
	// Sort by votes desc
	sort.Slice(allGifts, func(i, j int) bool {
		return allGifts[i].VoteCount > allGifts[j].VoteCount
	})

	res.AllGifts = allGifts

	return res, nil
}

type UserScore struct {
	UserID string
	Score  int
}

func (repo *InMemoryRepository) CheckMembership(ctx context.Context, eventID, userID string) (bool, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	members, ok := repo.Memberships[eventID]
	if !ok {
		return false, nil
	}
	for _, m := range members {
		if m.UserID == userID {
			return true, nil
		}
	}
	return false, nil
}
