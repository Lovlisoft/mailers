package saas

import (
	"context"
	"regexp"

	"github.com/axllent/mailpit/internal/logger"
	"github.com/axllent/mailpit/internal/storage"
	"github.com/leporo/sqlf"
	"github.com/lithammer/shortuuid/v4"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

var emailRegexp = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// ValidateEmail returns true if the email format is valid.
func ValidateEmail(email string) bool {
	return email != "" && emailRegexp.MatchString(email)
}

// HashPassword hashes a plain password with bcrypt.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrInvalidInput
	}
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// CheckPassword returns nil if the password matches the hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// UserCreate creates a new user. Email must be unique.
func UserCreate(ctx context.Context, email, password, name string) (*User, error) {
	email = trimLower(email)
	if !ValidateEmail(email) {
		return nil, ErrInvalidEmail
	}
	if password == "" {
		return nil, ErrInvalidInput
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	now := nowMilli()
	id := shortuuid.New()
	db := storage.GetDB()
	_, err = db.ExecContext(ctx, `INSERT INTO users (id, email, password_hash, name, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		id, email, hash, trim(name), now, now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrEmailExists
		}
		logger.Log().Errorf("[saas] user create: %v", err)
		return nil, err
	}
	return &User{
		ID:           id,
		Email:        email,
		PasswordHash: hash,
		Name:         trim(name),
		CreatedAt:    millisToTime(now),
		UpdatedAt:    millisToTime(now),
	}, nil
}

// UserGetByID returns a user by ID, or nil if not found.
func UserGetByID(ctx context.Context, id string) (*User, error) {
	var u User
	var createdAt, updatedAt int64
	err := sqlf.From("users").
		Select("id").To(&u.ID).
		Select("email").To(&u.Email).
		Select("password_hash").To(&u.PasswordHash).
		Select("name").To(&u.Name).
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
	u.CreatedAt = millisToTime(createdAt)
	u.UpdatedAt = millisToTime(updatedAt)
	return &u, nil
}

// UserGetByEmail returns a user by email, or nil if not found.
func UserGetByEmail(ctx context.Context, email string) (*User, error) {
	email = trimLower(email)
	var u User
	var createdAt, updatedAt int64
	err := sqlf.From("users").
		Select("id").To(&u.ID).
		Select("email").To(&u.Email).
		Select("password_hash").To(&u.PasswordHash).
		Select("name").To(&u.Name).
		Select("created_at").To(&createdAt).
		Select("updated_at").To(&updatedAt).
		Where("email = ?", email).
		QueryRowAndClose(ctx, storage.GetDB())
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	u.CreatedAt = millisToTime(createdAt)
	u.UpdatedAt = millisToTime(updatedAt)
	return &u, nil
}

// UserUpdatePassword updates the user's password.
func UserUpdatePassword(ctx context.Context, userID, newPassword string) error {
	if newPassword == "" {
		return ErrInvalidInput
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	now := nowMilli()
	res, err := storage.GetDB().ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`, hash, now, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// UserUpdateProfile updates name (and optionally email if provided and different).
func UserUpdateProfile(ctx context.Context, userID, name, email string) error {
	now := nowMilli()
	if email != "" {
		email = trimLower(email)
		if !ValidateEmail(email) {
			return ErrInvalidEmail
		}
		res, err := storage.GetDB().ExecContext(ctx, `UPDATE users SET name = ?, email = ?, updated_at = ? WHERE id = ?`, trim(name), email, now, userID)
		if err != nil {
			if isUniqueViolation(err) {
				return ErrEmailExists
			}
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return ErrNotFound
		}
		return nil
	}
	res, err := storage.GetDB().ExecContext(ctx, `UPDATE users SET name = ?, updated_at = ? WHERE id = ?`, trim(name), now, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
