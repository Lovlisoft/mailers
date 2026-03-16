package saas

import (
	"encoding/json"
	"net/http"

	"github.com/axllent/mailpit/internal/logger"
	"github.com/axllent/mailpit/internal/saas"
	"github.com/gorilla/mux"
)

// MailboxCreateBody for POST /api/v1/mailboxes
type MailboxCreateBody struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// MailboxInviteBody for POST /api/v1/mailboxes/:id/members
type MailboxInviteBody struct {
	Email string `json:"email"`
}

// SetCurrentMailboxBody for PUT /api/v1/mailboxes/current
type SetCurrentMailboxBody struct {
	MailboxID string `json:"mailbox_id"`
}

// ListMailboxesHandler GET /api/v1/mailboxes - list mailboxes the user can access
func ListMailboxesHandler(w http.ResponseWriter, r *http.Request) {
	sess, _ := Session(r)
	userID := GetUserID(sess)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	list, err := saas.MailboxListAccessibleByUser(r.Context(), userID)
	if err != nil {
		logger.Log().Errorf("[saas] list mailboxes: %v", err)
		http.Error(w, "failed to list mailboxes", http.StatusInternalServerError)
		return
	}
	out := make([]AuthMailbox, 0, len(list))
	for _, m := range list {
		out = append(out, AuthMailbox{ID: m.Mailbox.ID, Name: m.Mailbox.Name, Slug: m.Mailbox.Slug, Token: m.Mailbox.Token, Role: m.Role})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"mailboxes": out})
}

// SetCurrentMailboxHandler PUT /api/v1/mailboxes/current
func SetCurrentMailboxHandler(w http.ResponseWriter, r *http.Request) {
	sess, _ := Session(r)
	userID := GetUserID(sess)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body SetCurrentMailboxBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	body.MailboxID = trim(body.MailboxID)
	if body.MailboxID == "" {
		http.Error(w, "mailbox_id required", http.StatusBadRequest)
		return
	}
	ok, err := saas.UserCanAccessMailbox(r.Context(), body.MailboxID, userID)
	if err != nil || !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err := SetMailboxID(w, r, body.MailboxID); err != nil {
		logger.Log().Errorf("[saas] set current mailbox: %v", err)
		http.Error(w, "failed to set mailbox", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CreateMailboxHandler POST /api/v1/mailboxes
func CreateMailboxHandler(w http.ResponseWriter, r *http.Request) {
	sess, _ := Session(r)
	userID := GetUserID(sess)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var body MailboxCreateBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	body.Name = trim(body.Name)
	body.Slug = trim(body.Slug)
	if body.Name == "" {
		body.Name = "Nuevo buzón"
	}
	if body.Slug == "" {
		body.Slug = saas.NormalizeSlug(body.Name)
		if body.Slug == "" {
			body.Slug = "inbox"
		}
	}
	mb, err := saas.MailboxCreate(r.Context(), userID, body.Name, body.Slug)
	if err != nil {
		if err == saas.ErrSlugExists || err == saas.ErrInvalidSlug {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		logger.Log().Errorf("[saas] create mailbox: %v", err)
		http.Error(w, "failed to create mailbox", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(AuthMailbox{ID: mb.ID, Name: mb.Name, Slug: mb.Slug, Token: mb.Token, Role: "owner"})
}

// ListMembersHandler GET /api/v1/mailboxes/:id/members
func ListMembersHandler(w http.ResponseWriter, r *http.Request) {
	sess, _ := Session(r)
	userID := GetUserID(sess)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	mailboxID := vars["id"]
	if mailboxID == "" {
		http.Error(w, "mailbox id required", http.StatusBadRequest)
		return
	}
	ok, err := saas.UserCanAccessMailbox(r.Context(), mailboxID, userID)
	if err != nil || !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	members, err := saas.MemberListByMailbox(r.Context(), mailboxID)
	if err != nil {
		logger.Log().Errorf("[saas] list members: %v", err)
		http.Error(w, "failed to list members", http.StatusInternalServerError)
		return
	}
	// enrich with user email/name
	type MemberResp struct {
		ID        string `json:"id"`
		UserID    string `json:"user_id"`
		Email     string `json:"email"`
		Name      string `json:"name"`
		Role      string `json:"role"`
		InvitedBy string `json:"invited_by,omitempty"`
	}
	out := make([]MemberResp, 0, len(members))
	for _, m := range members {
		u, _ := saas.UserGetByID(r.Context(), m.UserID)
		email := ""
		name := ""
		if u != nil {
			email = u.Email
			name = u.Name
		}
		out = append(out, MemberResp{ID: m.ID, UserID: m.UserID, Email: email, Name: name, Role: m.Role, InvitedBy: m.InvitedBy})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"members": out})
}

// InviteMemberHandler POST /api/v1/mailboxes/:id/members
func InviteMemberHandler(w http.ResponseWriter, r *http.Request) {
	sess, _ := Session(r)
	userID := GetUserID(sess)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	mailboxID := vars["id"]
	if mailboxID == "" {
		http.Error(w, "mailbox id required", http.StatusBadRequest)
		return
	}
	role, err := saas.UserRoleInMailbox(r.Context(), mailboxID, userID)
	if err != nil || role != saas.RoleOwner {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var body MailboxInviteBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	body.Email = trim(body.Email)
	if body.Email == "" {
		http.Error(w, "email required", http.StatusBadRequest)
		return
	}
	err = saas.InviteByEmail(r.Context(), mailboxID, userID, body.Email)
	if err != nil {
		if err == saas.ErrNotFound {
			http.Error(w, "user not found with that email", http.StatusNotFound)
			return
		}
		if err == saas.ErrSlugExists {
			http.Error(w, "user is already a member", http.StatusConflict)
			return
		}
		logger.Log().Errorf("[saas] invite: %v", err)
		http.Error(w, "failed to invite", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RemoveMemberHandler DELETE /api/v1/mailboxes/:id/members/:user_id
func RemoveMemberHandler(w http.ResponseWriter, r *http.Request) {
	sess, _ := Session(r)
	userID := GetUserID(sess)
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	mailboxID := vars["id"]
	memberUserID := vars["user_id"]
	if mailboxID == "" || memberUserID == "" {
		http.Error(w, "mailbox id and user id required", http.StatusBadRequest)
		return
	}
	role, err := saas.UserRoleInMailbox(r.Context(), mailboxID, userID)
	if err != nil || role != saas.RoleOwner {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	err = saas.MemberRemove(r.Context(), mailboxID, memberUserID)
	if err != nil {
		if err == saas.ErrNotFound {
			http.Error(w, "member not found", http.StatusNotFound)
			return
		}
		logger.Log().Errorf("[saas] remove member: %v", err)
		http.Error(w, "failed to remove member", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
