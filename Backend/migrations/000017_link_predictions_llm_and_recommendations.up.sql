-- Migration: 000017_link_predictions_llm_and_recommendations.up.sql

ALTER TABLE productivity_predictions
    ADD COLUMN IF NOT EXISTS productivity_category VARCHAR(50),
    ADD COLUMN IF NOT EXISTS llm_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS llm_interpretation TEXT,
    ADD COLUMN IF NOT EXISTS llm_recommendations JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS llm_model VARCHAR(100),
    ADD COLUMN IF NOT EXISTS llm_error TEXT,
    ADD COLUMN IF NOT EXISTS llm_generated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS llm_attempts INTEGER NOT NULL DEFAULT 0;

ALTER TABLE productivity_predictions
    DROP CONSTRAINT IF EXISTS chk_productivity_predictions_llm_status;
ALTER TABLE productivity_predictions
    ADD CONSTRAINT chk_productivity_predictions_llm_status
    CHECK (llm_status IN ('pending', 'completed', 'failed'));

UPDATE productivity_predictions
SET productivity_category = CASE
    WHEN predicted_score >= 80.0 THEN 'Sangat Tinggi'
    WHEN predicted_score >= 65.0 THEN 'Baik'
    WHEN predicted_score >= 50.0 THEN 'Cukup'
    WHEN predicted_score >= 35.0 THEN 'Perlu Perhatian'
    ELSE 'Rendah'
END
WHERE productivity_category IS NULL;

ALTER TABLE recommendations
    ADD COLUMN IF NOT EXISTS prediction_id UUID;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_recommendations_prediction'
    ) THEN
        ALTER TABLE recommendations
            ADD CONSTRAINT fk_recommendations_prediction
            FOREIGN KEY (prediction_id) REFERENCES productivity_predictions (id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_recommendations_prediction_id
    ON recommendations (prediction_id);
