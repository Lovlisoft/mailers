package saas

import (
	"context"
	"net/http"
	"sync"

	"github.com/axllent/mailpit/config"
	"github.com/axllent/mailpit/internal/saas"
)

type contextKey string

const TenantContextKey contextKey = "mailpit_tenant_id"

var tenantMu sync.Mutex

// TenantMiddleware sets the request's tenant (mailbox ID) in context and config.TenantID when SaaSMode is on.
// Storage uses config.TenantID for table prefixing; this ensures API requests use the correct mailbox tables.
func TenantMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !config.SaaSMode {
			next(w, r)
			return
		}
		sess, _ := Session(r)
		mailboxID := GetMailboxID(sess)
		tenantID := ""
		if mailboxID != "" {
			tenantID = config.DBTenantID(saas.MailboxTenantID(mailboxID))
		}
		ctx := context.WithValue(r.Context(), TenantContextKey, tenantID)

		// Storage uses config.TenantID; set it for this request's duration
		tenantMu.Lock()
		prev := config.TenantID
		config.TenantID = tenantID
		next(w, r.WithContext(ctx))
		config.TenantID = prev
		tenantMu.Unlock()
	}
}

// TenantFromRequest returns the tenant ID for the request (for storage scoping), or empty if not set.
func TenantFromRequest(r *http.Request) string {
	v, _ := r.Context().Value(TenantContextKey).(string)
	return v
}
