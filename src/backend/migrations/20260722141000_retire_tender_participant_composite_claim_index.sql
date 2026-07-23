-- +goose NO TRANSACTION
-- +goose Up

DROP INDEX CONCURRENTLY IF EXISTS public.idx_tender_participant_sync_queue_claim;

-- +goose Down

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_queue_claim
    ON public.tender_participant_sync_queue (status, leased_until, trd_buy_id)
    WHERE status IN ('pending', 'error', 'running');
