-- Add partially_paid as a supported document status.
ALTER TABLE documents DROP CONSTRAINT IF EXISTS documents_status_check;

ALTER TABLE documents
ADD CONSTRAINT documents_status_check
CHECK (status IN ('draft', 'sent', 'partially_paid', 'paid', 'cancelled'));
