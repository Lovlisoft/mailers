// Package saas provides user and mailbox modeling for the Mailpit SaaS layer.
package saas

import "time"

// User represents a SaaS user. Each user can own one or more mailboxes.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Mailbox represents a mailbox (buzón) owned by a user.
// Each mailbox has its own isolated message storage via TenantID.
// Token is the unique token for receiving mail (SMTP/API); only this mailbox sees those messages.
type Mailbox struct {
	ID        string
	UserID    string
	Name      string
	Slug      string // unique identifier for display/URLs (e.g. "proyecto-x")
	Token     string // unique token for receiving mail; used in SMTP/auth to scope messages
	CreatedAt time.Time
	UpdatedAt time.Time
}

// MailboxMember represents a user's access to a mailbox (owner or invited member).
type MailboxMember struct {
	ID        string
	MailboxID string
	UserID    string
	Role      string // "owner" | "member"
	InvitedBy string // user ID who invited (empty for owner)
	CreatedAt time.Time
}
