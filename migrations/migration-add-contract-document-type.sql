-- Add contract as a supported document type for existing installations.
ALTER TABLE documents
DROP CONSTRAINT IF EXISTS documents_type_check;

ALTER TABLE documents
ADD CONSTRAINT documents_type_check
CHECK (type IN ('contract', 'account', 'act', 'invoice'));
