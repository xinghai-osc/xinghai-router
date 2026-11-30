package app

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type usageLogQueryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

const usageModelSearchLimit = 64

func (window usageRateWindow) narrowLogWindow() bool {
	return window.start != nil && window.end.Sub(*window.start) <= time.Hour
}

func (s *Service) serveUsageLogSearch(w http.ResponseWriter, r *http.Request, query func(*http.Request, usageLogQueryer, usageRateWindow, string, []any) (map[string]any, error)) {
	window := newUsageRateWindow(r, time.Now())
	reader, tx, models, err := s.usageLogSearch(r, window)
	var result map[string]any
	if err == nil {
		where, args := usageLogFilters(r, window, models)
		result, err = query(r, reader, window, where, args)
		if tx != nil {
			_ = tx.Rollback(r.Context())
		}
	}
	if err != nil {
		log.Printf("query usage logs: %v", err)
		writeError(w, 500, "internal_error", "query failed")
		return
	}
	writeJSON(w, 200, result)
}

func (s *Service) usageLogSearch(r *http.Request, window usageRateWindow) (usageLogQueryer, pgx.Tx, []string, error) {
	q := r.URL.Query()
	model := strings.TrimSpace(q.Get("model"))
	if model == "" || window.narrowLogWindow() || q.Get("request_id") != "" || q.Get("user_id") != "" || q.Get("channel_id") != "" || q.Get("group_id") != "" || q.Get("status") == "in_progress" {
		return s.db, nil, nil, nil
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, nil, nil, err
	}
	var count int
	var matches []string
	err = tx.QueryRow(ctx, `with recursive names(model, n) as (
		(select model, 1 from request_logs order by model limit 1)
		union all
		select next.model, names.n+1 from names cross join lateral (
			select model from request_logs where model > names.model order by model limit 1
		) next where names.n <= $2
	) select count(*), coalesce(array_agg(model) filter (where model ilike $1`+likeEscapeClause+`), '{}'::text[]) from names`, "%"+escapeLikePattern(model)+"%", usageModelSearchLimit).Scan(&count, &matches)
	if err != nil {
		_ = tx.Rollback(ctx)
		return nil, nil, nil, err
	}
	if count > usageModelSearchLimit {
		_ = tx.Rollback(ctx)
		return s.db, nil, nil, nil
	}
	return tx, tx, matches, nil
}
