package app

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const insertContentAudit = `insert into request_content_audits(id,request_id,user_id,api_key_id,model,endpoint,decision,matched_rule_ids,request_bytes,content_length,content_hash,excerpt)
	values($1,$2,$3,$4,$5,$6,$7,$8::text[],$9,$10,$11,$12) on conflict(request_id) do update set decision=excluded.decision,matched_rule_ids=excluded.matched_rule_ids,request_bytes=excluded.request_bytes,content_length=excluded.content_length,content_hash=excluded.content_hash,excerpt=excluded.excerpt`

func (w *backgroundWriter) runAudits(ctx context.Context, db *pgxpool.Pool) {
	const batchSize = 256
	rows := make([][]any, 0, batchSize)
	for first := range w.audits {
		rows = append(rows[:0], first)
		for range min(len(w.audits), batchSize-1) {
			rows = append(rows, <-w.audits)
		}
		taskCtx, cancel := context.WithTimeout(ctx, backgroundTaskBudget)
		writeContentAudits(taskCtx, db, rows)
		cancel()
		clear(rows)
	}
}

func writeContentAudits(ctx context.Context, db *pgxpool.Pool, rows [][]any) {
	if len(rows) > 1 {
		var batch pgx.Batch
		for _, args := range rows {
			batch.Queue(insertContentAudit, args...)
		}
		if db.SendBatch(ctx, &batch).Close() == nil {
			return
		}
	}
	for _, args := range rows {
		if ctx.Err() != nil {
			return
		}
		_, _ = db.Exec(ctx, insertContentAudit, args...)
	}
}
