-- Migration: 000017_link_predictions_llm_and_recommendations.down.sql

DROP INDEX IF EXISTS idx_recommendations_prediction_id;
ALTER TABLE recommendations DROP CONSTRAINT IF EXISTS fk_recommendations_prediction;
ALTER TABLE recommendations DROP COLUMN IF EXISTS prediction_id;

ALTER TABLE productivity_predictions DROP CONSTRAINT IF EXISTS chk_productivity_predictions_llm_status;
ALTER TABLE productivity_predictions
    DROP COLUMN IF EXISTS llm_attempts,
    DROP COLUMN IF EXISTS llm_generated_at,
    DROP COLUMN IF EXISTS llm_error,
    DROP COLUMN IF EXISTS llm_model,
    DROP COLUMN IF EXISTS llm_recommendations,
    DROP COLUMN IF EXISTS llm_interpretation,
    DROP COLUMN IF EXISTS llm_status,
    DROP COLUMN IF EXISTS productivity_category;
