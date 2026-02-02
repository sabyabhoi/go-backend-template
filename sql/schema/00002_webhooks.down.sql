-- Drop webhooks table and related objects
DROP INDEX IF EXISTS idx_webhooks_processed;
DROP INDEX IF EXISTS idx_webhooks_received_at;
DROP INDEX IF EXISTS idx_webhooks_event_type;
DROP INDEX IF EXISTS idx_webhooks_source;
DROP TABLE IF EXISTS webhooks;
