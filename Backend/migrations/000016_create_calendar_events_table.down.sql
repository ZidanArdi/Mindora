-- Migration: 000016_create_calendar_events_table.down.sql

UPDATE recommendations SET status = 'completed' WHERE status = 'scheduled';

ALTER TABLE recommendations DROP CONSTRAINT IF EXISTS chk_recommendations_status;
ALTER TABLE recommendations ADD CONSTRAINT chk_recommendations_status
    CHECK (status IN ('pending', 'dismissed', 'completed', 'expired', 'invalidated'));

DROP TABLE IF EXISTS calendar_events;
