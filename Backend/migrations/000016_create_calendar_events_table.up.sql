-- Migration: 000016_create_calendar_events_table.up.sql

CREATE TABLE IF NOT EXISTS calendar_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    recommendation_id UUID,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    event_type VARCHAR(30) NOT NULL DEFAULT 'study',
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_calendar_events_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_calendar_events_recommendation FOREIGN KEY (recommendation_id) REFERENCES recommendations (id) ON DELETE SET NULL,
    CONSTRAINT chk_calendar_events_type CHECK (event_type IN ('lecture', 'study', 'deadline', 'meeting', 'recommendation')),
    CONSTRAINT chk_calendar_events_time_order CHECK (end_at > start_at)
);

CREATE INDEX IF NOT EXISTS idx_calendar_events_user_start
    ON calendar_events (user_id, start_at)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_calendar_events_deleted_at
    ON calendar_events (deleted_at);

CREATE UNIQUE INDEX IF NOT EXISTS uq_calendar_events_user_recommendation
    ON calendar_events (user_id, recommendation_id)
    WHERE recommendation_id IS NOT NULL AND deleted_at IS NULL;

-- Permit 'scheduled' status when a recommendation is explicitly converted into a calendar event
ALTER TABLE recommendations DROP CONSTRAINT IF EXISTS chk_recommendations_status;
ALTER TABLE recommendations ADD CONSTRAINT chk_recommendations_status
    CHECK (status IN ('pending', 'scheduled', 'dismissed', 'completed', 'expired', 'invalidated'));
