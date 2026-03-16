package saas

import (
	"net/http"

	"github.com/axllent/mailpit/config"
	"github.com/gorilla/sessions"
)

const sessionName = "mailpit_saas"
const keyUserID = "user_id"
const keyMailboxID = "mailbox_id"

var store *sessions.CookieStore

func initStore() {
	if store == nil && config.SaaSMode && config.SessionSecret != "" {
		store = sessions.NewCookieStore([]byte(config.SessionSecret))
		store.Options.Path = config.Webroot
		if config.Webroot != "/" {
			store.Options.Path = config.Webroot
		}
		store.Options.HttpOnly = true
		store.Options.SameSite = http.SameSiteLaxMode
		store.Options.Secure = config.UITLSCert != ""
		store.Options.MaxAge = 7 * 24 * 3600 // 7 days
	}
}

// Session returns the session for the request (only valid when SaaSMode is true).
func Session(r *http.Request) (*sessions.Session, error) {
	initStore()
	if store == nil {
		return nil, nil
	}
	return store.Get(r, sessionName)
}

// SaveUser saves user_id and optionally mailbox_id in the session.
func SaveUser(w http.ResponseWriter, r *http.Request, userID, mailboxID string) error {
	sess, err := Session(r)
	if err != nil || sess == nil {
		return err
	}
	sess.Values[keyUserID] = userID
	if mailboxID != "" {
		sess.Values[keyMailboxID] = mailboxID
	}
	return sess.Save(r, w)
}

// GetUserID returns the session user_id.
func GetUserID(sess *sessions.Session) string {
	if sess == nil {
		return ""
	}
	v, _ := sess.Values[keyUserID].(string)
	return v
}

// GetMailboxID returns the session mailbox_id (current mailbox).
func GetMailboxID(sess *sessions.Session) string {
	if sess == nil {
		return ""
	}
	v, _ := sess.Values[keyMailboxID].(string)
	return v
}

// SetMailboxID updates the current mailbox in the session.
func SetMailboxID(w http.ResponseWriter, r *http.Request, mailboxID string) error {
	sess, err := Session(r)
	if err != nil || sess == nil {
		return err
	}
	sess.Values[keyMailboxID] = mailboxID
	return sess.Save(r, w)
}

// Clear clears the session (logout).
func Clear(w http.ResponseWriter, r *http.Request) error {
	sess, err := Session(r)
	if err != nil || sess == nil {
		return err
	}
	sess.Options.MaxAge = -1
	return sess.Save(r, w)
}
