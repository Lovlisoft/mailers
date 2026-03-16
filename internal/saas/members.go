package saas

import (
	"context"
	"database/sql"
	"strings"

	"github.com/axllent/mailpit/internal/logger"
	"github.com/axllent/mailpit/internal/storage"
	"github.com/leporo/sqlf"
	"github.com/lithammer/shortuuid/v4"
)

const RoleOwner = "owner"
const RoleMember = "member"

// MemberAdd adds a user to a mailbox (invite). Use role "owner" when creating the mailbox for the creator.
// invitedBy is the user ID of the inviter (empty for owner).
func MemberAdd(ctx context.Context, mailboxID, userID, role, invitedBy string) error {
	role = strings.TrimSpace(strings.ToLower(role))
	if role != RoleOwner && role != RoleMember {
		role = RoleMember
	}
	now := nowMilli()
	id := shortuuid.New()
	_, err := storage.GetDB().ExecContext(ctx,
		`INSERT INTO mailbox_members (id, mailbox_id, user_id, role, invited_by, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		id, mailboxID, userID, role, nullIfEmpty(invitedBy), now)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrSlugExists // reuse: already a member
		}
		return err
	}
	return nil
}

// MemberListByMailbox returns all members of a mailbox.
func MemberListByMailbox(ctx context.Context, mailboxID string) ([]*MailboxMember, error) {
	db := storage.GetDB()
	q := sqlf.From("mailbox_members").
		Select("id").Select("mailbox_id").Select("user_id").Select("role").Select("invited_by").Select("created_at").
		Where("mailbox_id = ?", mailboxID).
		OrderBy("created_at ASC")
	var list []*MailboxMember
	err := q.QueryAndClose(ctx, db, func(row *sql.Rows) {
		var m MailboxMember
		var invitedBy sql.NullString
		var createdAt int64
		if err := row.Scan(&m.ID, &m.MailboxID, &m.UserID, &m.Role, &invitedBy, &createdAt); err != nil {
			logger.Log().Errorf("[saas] member list scan: %v", err)
			return
		}
		if invitedBy.Valid {
			m.InvitedBy = invitedBy.String
		}
		m.CreatedAt = millisToTime(createdAt)
		list = append(list, &m)
	})
	if err != nil {
		return nil, err
	}
	return list, nil
}

// MemberRemove removes a user from a mailbox. Owners cannot be removed this way (delete mailbox instead).
func MemberRemove(ctx context.Context, mailboxID, userID string) error {
	res, err := storage.GetDB().ExecContext(ctx,
		`DELETE FROM mailbox_members WHERE mailbox_id = ? AND user_id = ? AND role = ?`,
		mailboxID, userID, RoleMember)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// UserRoleInMailbox returns the user's role in the mailbox ("owner", "member") or "" if no access.
func UserRoleInMailbox(ctx context.Context, mailboxID, userID string) (string, error) {
	var role string
	err := sqlf.From("mailbox_members").
		Select("role").To(&role).
		Where("mailbox_id = ?", mailboxID).
		Where("user_id = ?", userID).
		QueryRowAndClose(ctx, storage.GetDB())
	if err != nil {
		if isNoRows(err) {
			return "", nil
		}
		return "", err
	}
	return role, nil
}

// UserCanAccessMailbox returns true if the user is owner or member of the mailbox.
func UserCanAccessMailbox(ctx context.Context, mailboxID, userID string) (bool, error) {
	role, err := UserRoleInMailbox(ctx, mailboxID, userID)
	return role == RoleOwner || role == RoleMember, err
}

// InviteByEmail adds the user with the given email to the mailbox as member. Returns ErrNotFound if user not found, ErrEmailExists if already member.
func InviteByEmail(ctx context.Context, mailboxID, inviterUserID, inviteeEmail string) error {
	inviteeEmail = trimLower(inviteeEmail)
	u, err := UserGetByEmail(ctx, inviteeEmail)
	if err != nil || u == nil {
		return ErrNotFound
	}
	return MemberAdd(ctx, mailboxID, u.ID, RoleMember, inviterUserID)
}

// MailboxListAccessibleByUser returns all mailboxes the user can access (owned + invited), with role.
func MailboxListAccessibleByUser(ctx context.Context, userID string) ([]*MailboxWithRole, error) {
	db := storage.GetDB()
	rows, err := db.QueryContext(ctx, `SELECT m.role, b.id, b.user_id, b.name, b.slug, b.token, b.created_at, b.updated_at
		FROM mailbox_members m
		JOIN mailboxes b ON b.id = m.mailbox_id
		WHERE m.user_id = ?
		ORDER BY b.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*MailboxWithRole
	for rows.Next() {
		var role string
		var m Mailbox
		var token sql.NullString
		var createdAt, updatedAt int64
		if err := rows.Scan(&role, &m.ID, &m.UserID, &m.Name, &m.Slug, &token, &createdAt, &updatedAt); err != nil {
			logger.Log().Errorf("[saas] mailbox accessible list scan: %v", err)
			continue
		}
		if token.Valid {
			m.Token = token.String
		}
		m.CreatedAt = millisToTime(createdAt)
		m.UpdatedAt = millisToTime(updatedAt)
		list = append(list, &MailboxWithRole{Mailbox: &m, Role: role})
	}
	return list, rows.Err()
}

// MailboxWithRole pairs a mailbox with the current user's role.
type MailboxWithRole struct {
	Mailbox *Mailbox
	Role    string
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
