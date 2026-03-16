package saas

import (
	"context"
	"database/sql"
	"regexp"
	"strings"

	"github.com/axllent/mailpit/internal/logger"
	"github.com/axllent/mailpit/internal/storage"
	"github.com/leporo/sqlf"
	"github.com/lithammer/shortuuid/v4"
)

// Slug must be alphanumeric, hyphen, underscore; 1–100 chars. Used for SMTP/API routing.
var slugRegexp = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,99}$`)

// MailboxTenantID returns the TenantID prefix to use for this mailbox's message storage.
// Use with config.TenantID so that mailbox, mailbox_data, etc. are scoped to this mailbox.
// Pass the result to config.TenantID; config.DBTenantID will normalize it for table names.
func MailboxTenantID(mailboxID string) string {
	return "mb_" + mailboxID
}

// NormalizeSlug lowercases and trims a slug.
func NormalizeSlug(slug string) string {
	return strings.TrimSpace(strings.ToLower(slug))
}

// ValidateSlug returns true if the slug is valid.
func ValidateSlug(slug string) bool {
	return slug != "" && slugRegexp.MatchString(slug)
}

// MailboxCreate creates a new mailbox for a user. Slug must be unique globally.
func MailboxCreate(ctx context.Context, userID, name, slug string) (*Mailbox, error) {
	name = trim(name)
	slug = NormalizeSlug(slug)
	if name == "" {
		return nil, ErrInvalidInput
	}
	if !ValidateSlug(slug) {
		return nil, ErrInvalidSlug
	}
	// ensure user exists
	u, err := UserGetByID(ctx, userID)
	if err != nil || u == nil {
		return nil, ErrNotFound
	}
	now := nowMilli()
	id := shortuuid.New()
	token := shortuuid.New() // unique token for receiving mail into this mailbox
	db := storage.GetDB()
	_, err = db.ExecContext(ctx, `INSERT INTO mailboxes (id, user_id, name, slug, token, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, userID, name, slug, token, now, now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSlugExists
		}
		logger.Log().Errorf("[saas] mailbox create: %v", err)
		return nil, err
	}
	// owner is also a member with role "owner"
	if err := MemberAdd(ctx, id, userID, "owner", ""); err != nil {
		logger.Log().Errorf("[saas] mailbox create owner member: %v", err)
	}
	return &Mailbox{
		ID:        id,
		UserID:    userID,
		Name:      name,
		Slug:      slug,
		Token:     token,
		CreatedAt: millisToTime(now),
		UpdatedAt: millisToTime(now),
	}, nil
}

// MailboxGetByID returns a mailbox by ID, or nil if not found.
func MailboxGetByID(ctx context.Context, id string) (*Mailbox, error) {
	var m Mailbox
	var createdAt, updatedAt int64
	var token sql.NullString
	err := sqlf.From("mailboxes").
		Select("id").To(&m.ID).
		Select("user_id").To(&m.UserID).
		Select("name").To(&m.Name).
		Select("slug").To(&m.Slug).
		Select("token").To(&token).
		Select("created_at").To(&createdAt).
		Select("updated_at").To(&updatedAt).
		Where("id = ?", id).
		QueryRowAndClose(ctx, storage.GetDB())
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if token.Valid {
		m.Token = token.String
	}
	m.CreatedAt = millisToTime(createdAt)
	m.UpdatedAt = millisToTime(updatedAt)
	return &m, nil
}

// MailboxGetBySlug returns a mailbox by slug, or nil if not found.
func MailboxGetBySlug(ctx context.Context, slug string) (*Mailbox, error) {
	slug = NormalizeSlug(slug)
	if slug == "" {
		return nil, nil
	}
	var m Mailbox
	var createdAt, updatedAt int64
	var token sql.NullString
	err := sqlf.From("mailboxes").
		Select("id").To(&m.ID).
		Select("user_id").To(&m.UserID).
		Select("name").To(&m.Name).
		Select("slug").To(&m.Slug).
		Select("token").To(&token).
		Select("created_at").To(&createdAt).
		Select("updated_at").To(&updatedAt).
		Where("slug = ?", slug).
		QueryRowAndClose(ctx, storage.GetDB())
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	if token.Valid {
		m.Token = token.String
	}
	m.CreatedAt = millisToTime(createdAt)
	m.UpdatedAt = millisToTime(updatedAt)
	return &m, nil
}

// MailboxGetByToken returns a mailbox by its unique token, or nil if not found.
func MailboxGetByToken(ctx context.Context, token string) (*Mailbox, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil
	}
	var m Mailbox
	var createdAt, updatedAt int64
	err := sqlf.From("mailboxes").
		Select("id").To(&m.ID).
		Select("user_id").To(&m.UserID).
		Select("name").To(&m.Name).
		Select("slug").To(&m.Slug).
		Select("token").To(&m.Token).
		Select("created_at").To(&createdAt).
		Select("updated_at").To(&updatedAt).
		Where("token = ?", token).
		QueryRowAndClose(ctx, storage.GetDB())
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	m.CreatedAt = millisToTime(createdAt)
	m.UpdatedAt = millisToTime(updatedAt)
	return &m, nil
}

// MailboxListByUserID returns all mailboxes owned by the user, ordered by created_at desc.
func MailboxListByUserID(ctx context.Context, userID string) ([]*Mailbox, error) {
	db := storage.GetDB()
	q := sqlf.From("mailboxes").
		Select("id").Select("user_id").Select("name").Select("slug").Select("token").Select("created_at").Select("updated_at").
		Where("user_id = ?", userID).
		OrderBy("created_at DESC")
	var list []*Mailbox
	err := q.QueryAndClose(ctx, db, func(row *sql.Rows) {
		var m Mailbox
		var token sql.NullString
		var createdAt, updatedAt int64
		if err := row.Scan(&m.ID, &m.UserID, &m.Name, &m.Slug, &token, &createdAt, &updatedAt); err != nil {
			logger.Log().Errorf("[saas] mailbox list scan: %v", err)
			return
		}
		if token.Valid {
			m.Token = token.String
		}
		m.CreatedAt = millisToTime(createdAt)
		m.UpdatedAt = millisToTime(updatedAt)
		list = append(list, &m)
	})
	if err != nil {
		return nil, err
	}
	return list, nil
}

// MailboxUpdate updates name and/or slug. Slug must remain unique.
func MailboxUpdate(ctx context.Context, mailboxID, name, slug string) (*Mailbox, error) {
	m, err := MailboxGetByID(ctx, mailboxID)
	if err != nil || m == nil {
		return nil, ErrNotFound
	}
	now := nowMilli()
	db := storage.GetDB()
	if name != "" {
		m.Name = trim(name)
	}
	if slug != "" {
		slug = NormalizeSlug(slug)
		if !ValidateSlug(slug) {
			return nil, ErrInvalidSlug
		}
		m.Slug = slug
	}
	_, err = db.ExecContext(ctx, `UPDATE mailboxes SET name = ?, slug = ?, updated_at = ? WHERE id = ?`, m.Name, m.Slug, now, mailboxID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSlugExists
		}
		return nil, err
	}
	m.UpdatedAt = millisToTime(now)
	return m, nil
}

// MailboxDelete deletes a mailbox. Caller should ensure the user owns it.
func MailboxDelete(ctx context.Context, mailboxID string) error {
	res, err := storage.GetDB().ExecContext(ctx, `DELETE FROM mailboxes WHERE id = ?`, mailboxID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}