package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureDocumentSchema creates the documents table and keeps its type constraint
// compatible with the document types supported by the application.
func EnsureDocumentSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
CREATE TABLE IF NOT EXISTS documents (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_id INT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL CHECK (type IN ('contract', 'account', 'act', 'invoice')),
    number VARCHAR(100) NOT NULL,
    amount DECIMAL(15,2) NOT NULL DEFAULT 0,
    date DATE NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'sent', 'partially_paid', 'paid', 'cancelled')),
    file_name VARCHAR(255),
    file_path VARCHAR(500),
    file_size BIGINT,
    mime_type VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_documents_user_id ON documents(user_id);
CREATE INDEX IF NOT EXISTS idx_documents_client_id ON documents(client_id);
CREATE INDEX IF NOT EXISTS idx_documents_type ON documents(type);
CREATE INDEX IF NOT EXISTS idx_documents_status ON documents(status);

DO $ensure_document_type$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conrelid = 'documents'::regclass
          AND conname = 'documents_type_check'
          AND pg_get_constraintdef(oid) LIKE '%contract%'
    ) THEN
        ALTER TABLE documents DROP CONSTRAINT IF EXISTS documents_type_check;
        ALTER TABLE documents
            ADD CONSTRAINT documents_type_check
            CHECK (type IN ('contract', 'account', 'act', 'invoice'));
    END IF;
END
$ensure_document_type$;

DO $ensure_document_status$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conrelid = 'documents'::regclass
          AND conname = 'documents_status_check'
          AND pg_get_constraintdef(oid) LIKE '%partially_paid%'
    ) THEN
        ALTER TABLE documents DROP CONSTRAINT IF EXISTS documents_status_check;
        ALTER TABLE documents
            ADD CONSTRAINT documents_status_check
            CHECK (status IN ('draft', 'sent', 'partially_paid', 'paid', 'cancelled'));
    END IF;
END
$ensure_document_status$;
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure document schema: %w", err)
	}
	return nil
}
