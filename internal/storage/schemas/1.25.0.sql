-- SaaS: token único por buzón (para recibir correo) y miembros/invitaciones
-- Cada buzón tiene un token; los usuarios pueden ser dueños o invitados a buzones.

-- Token único por buzón: usado en SMTP/API para dirigir el correo a este buzón
ALTER TABLE mailboxes ADD COLUMN token TEXT;

-- Backfill token para mailboxes existentes (slug como base hasta generar UUID)
UPDATE mailboxes SET token = lower(hex(randomblob(11))) WHERE token IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_mailboxes_token ON mailboxes (token);

-- Tabla de miembros: quién tiene acceso a cada buzón (owner = creador, member = invitado)
CREATE TABLE IF NOT EXISTS mailbox_members (
	id TEXT NOT NULL PRIMARY KEY,
	mailbox_id TEXT NOT NULL,
	user_id TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT 'member',
	invited_by TEXT,
	created_at INTEGER NOT NULL,
	FOREIGN KEY (mailbox_id) REFERENCES mailboxes(id) ON DELETE CASCADE,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (invited_by) REFERENCES users(id) ON DELETE SET NULL,
	UNIQUE(mailbox_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_mailbox_members_mailbox ON mailbox_members (mailbox_id);
CREATE INDEX IF NOT EXISTS idx_mailbox_members_user ON mailbox_members (user_id);
