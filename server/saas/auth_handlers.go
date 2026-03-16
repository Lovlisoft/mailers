package saas

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/axllent/mailpit/internal/logger"
	"github.com/axllent/mailpit/internal/saas"
)

// AuthRegisterBody is the JSON body for POST /api/v1/auth/register
type AuthRegisterBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// AuthLoginBody is the JSON body for POST /api/v1/auth/login
type AuthLoginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthMeResponse is the JSON response for GET /api/v1/auth/me
type AuthMeResponse struct {
	User     *AuthUser     `json:"user,omitempty"`
	Mailbox  *AuthMailbox  `json:"mailbox,omitempty"`
	Mailboxes []AuthMailbox `json:"mailboxes,omitempty"`
}

type AuthUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type AuthMailbox struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Token string `json:"token"`
	Role  string `json:"role,omitempty"`
}

// RegisterHandler handles POST /api/v1/auth/register
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body AuthRegisterBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	body.Email = trim(body.Email)
	body.Password = trim(body.Password)
	body.Name = trim(body.Name)
	if body.Email == "" || body.Password == "" {
		http.Error(w, "email and password required", http.StatusBadRequest)
		return
	}
	u, err := saas.UserCreate(r.Context(), body.Email, body.Password, body.Name)
	if err != nil {
		if err == saas.ErrEmailExists {
			http.Error(w, "email already registered", http.StatusConflict)
			return
		}
		if err == saas.ErrInvalidEmail {
			http.Error(w, "invalid email", http.StatusBadRequest)
			return
		}
		logger.Log().Errorf("[saas] register: %v", err)
		http.Error(w, "registration failed", http.StatusInternalServerError)
		return
	}
	// Create default mailbox for the new user
	slug := "inbox"
	if u.Name != "" {
		slug = slugFromName(u.Name)
	}
	mb, err := saas.MailboxCreate(r.Context(), u.ID, "Mi buzón", slug)
	if err != nil {
		logger.Log().Errorf("[saas] register default mailbox: %v", err)
		// still log the user in
	}
	mailboxID := ""
	token := ""
	if mb != nil {
		mailboxID = mb.ID
		token = mb.Token
	}
	if err := SaveUser(w, r, u.ID, mailboxID); err != nil {
		logger.Log().Errorf("[saas] register session: %v", err)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(AuthMeResponse{
		User:    &AuthUser{ID: u.ID, Email: u.Email, Name: u.Name},
		Mailbox: &AuthMailbox{ID: mailboxID, Name: "Mi buzón", Slug: slug, Token: token, Role: "owner"},
	})
}

func slugFromName(name string) string {
	s := strings.ToLower(name)
	var b []byte
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b = append(b, byte(c))
		} else if c == ' ' && len(b) > 0 && b[len(b)-1] != '-' {
			b = append(b, '-')
		}
	}
	if len(b) == 0 {
		return "inbox"
	}
	return string(b)
}

// LoginHandler handles POST /api/v1/auth/login
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body AuthLoginBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	body.Email = trim(body.Email)
	body.Password = trim(body.Password)
	if body.Email == "" || body.Password == "" {
		http.Error(w, "email and password required", http.StatusBadRequest)
		return
	}
	u, err := saas.UserGetByEmail(r.Context(), body.Email)
	if err != nil || u == nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}
	if !saas.CheckPassword(u.PasswordHash, body.Password) {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}
	list, err := saas.MailboxListAccessibleByUser(r.Context(), u.ID)
	if err != nil || len(list) == 0 {
		// no mailbox yet
		if err := SaveUser(w, r, u.ID, ""); err != nil {
			logger.Log().Errorf("[saas] login session: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AuthMeResponse{
			User: &AuthUser{ID: u.ID, Email: u.Email, Name: u.Name},
		})
		return
	}
	// use first mailbox as current
	first := list[0]
	if err := SaveUser(w, r, u.ID, first.Mailbox.ID); err != nil {
		logger.Log().Errorf("[saas] login session: %v", err)
	}
	mbResp := AuthMailbox{ID: first.Mailbox.ID, Name: first.Mailbox.Name, Slug: first.Mailbox.Slug, Token: first.Mailbox.Token, Role: first.Role}
	mailboxes := make([]AuthMailbox, 0, len(list))
	for _, m := range list {
		mailboxes = append(mailboxes, AuthMailbox{ID: m.Mailbox.ID, Name: m.Mailbox.Name, Slug: m.Mailbox.Slug, Token: m.Mailbox.Token, Role: m.Role})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(AuthMeResponse{
		User:      &AuthUser{ID: u.ID, Email: u.Email, Name: u.Name},
		Mailbox:   &mbResp,
		Mailboxes: mailboxes,
	})
}

// LogoutHandler handles POST /api/v1/auth/logout
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if err := Clear(w, r); err != nil {
		logger.Log().Errorf("[saas] logout: %v", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// MeHandler handles GET /api/v1/auth/me
func MeHandler(w http.ResponseWriter, r *http.Request) {
	sess, err := Session(r)
	if err != nil || sess == nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AuthMeResponse{})
		return
	}
	userID := GetUserID(sess)
	if userID == "" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AuthMeResponse{})
		return
	}
	u, err := saas.UserGetByID(r.Context(), userID)
	if err != nil || u == nil {
		_ = Clear(w, r)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AuthMeResponse{})
		return
	}
	list, _ := saas.MailboxListAccessibleByUser(r.Context(), u.ID)
	mailboxes := make([]AuthMailbox, 0, len(list))
	for _, m := range list {
		mailboxes = append(mailboxes, AuthMailbox{ID: m.Mailbox.ID, Name: m.Mailbox.Name, Slug: m.Mailbox.Slug, Token: m.Mailbox.Token, Role: m.Role})
	}
	mailboxID := GetMailboxID(sess)
	var current *AuthMailbox
	for _, m := range list {
		if m.Mailbox.ID == mailboxID {
			current = &AuthMailbox{ID: m.Mailbox.ID, Name: m.Mailbox.Name, Slug: m.Mailbox.Slug, Token: m.Mailbox.Token, Role: m.Role}
			break
		}
	}
	if current == nil && len(list) > 0 {
		// session had stale mailbox; set to first
		current = &AuthMailbox{ID: list[0].Mailbox.ID, Name: list[0].Mailbox.Name, Slug: list[0].Mailbox.Slug, Token: list[0].Mailbox.Token, Role: list[0].Role}
		_ = SetMailboxID(w, r, list[0].Mailbox.ID)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(AuthMeResponse{
		User:      &AuthUser{ID: u.ID, Email: u.Email, Name: u.Name},
		Mailbox:   current,
		Mailboxes: mailboxes,
	})
}

func trim(s string) string {
	return strings.TrimSpace(s)
}
