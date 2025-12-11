package models

import "time"

type EventStatus string

const (
	StatusDraft        EventStatus = "DRAFT"
	StatusRegistration EventStatus = "REGISTRATION"
	StatusMatched      EventStatus = "MATCHED"
	StatusVoting       EventStatus = "VOTING"
	StatusCompleted    EventStatus = "COMPLETED"
)

type Event struct {
	ID        string      `json:"id" db:"id"`
	OwnerID   string      `json:"owner_id" db:"owner_id"`
	Name      string      `json:"name" db:"name"`
	Status    EventStatus `json:"status" db:"status"`
	JoinCode  string      `json:"join_code" db:"join_code"`
	CreatedAt time.Time   `json:"created_at" db:"created_at"`

	// Optional fields for response
	Members []Membership `json:"members,omitempty"`
}

type MembershipStatus string

const (
	MemberInvited  MembershipStatus = "INVITED"
	MemberJoined   MembershipStatus = "JOINED"
	MemberDeclined MembershipStatus = "DECLINED"
)

type Membership struct {
	EventID      string           `json:"event_id" db:"event_id"`
	UserID       string           `json:"user_id" db:"user_id"`
	Status       MembershipStatus `json:"status" db:"status"`
	TargetUserID *string          `json:"target_user_id,omitempty" db:"target_user_id"`
	GiftImageURL *string          `json:"gift_image_url,omitempty" db:"gift_image_url"`
	GiftVideoURL *string          `json:"gift_video_url,omitempty" db:"gift_video_url"`
	GiftComment  *string          `json:"gift_comment,omitempty" db:"gift_comment"`
	GiftTitle    *string          `json:"gift_title,omitempty" db:"gift_title"`

	// Joined fields
	User     *User `json:"user,omitempty"`
	TargetUser *User `json:"target_user,omitempty"`
}
