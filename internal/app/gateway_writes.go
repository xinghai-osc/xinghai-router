package app

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const insertRequestLog = `insert into request_logs(id,request_id,user_id,api_key_id,channel_id,channel_key_id,group_id,model,status_code,prompt_tokens,completion_tokens,total_tokens,duration_ms,first_token_ms,error_code,client_ip,user_agent,error_detail,subscription_covered,request_path,upstream_path)
	values($1::uuid,$2::text,$3::bigint,$4::uuid,nullif($5,0),nullif($6,'')::uuid,nullif($7,'')::uuid,$8,$9::int,$10::int,$11::int,$12::int,$13::int,$14::int,nullif($15,''),$16,$17,$18,$19,$20,$21)`

type requestLogWrite []any

const settlementQueueGrace = 100 * time.Millisecond

func newRequestLogWrite(ctx context.Context, key keyContext, channelID int64, channelKeyID, model string, status, prompt, completion, total int, d time.Duration, code, detail string, firstToken *int) requestLogWrite {
	id, _ := randomID()
	info := clientInfoFromContext(ctx)
	access, _ := ctx.Value(subscriptionCoveredKey{}).(subscriptionAccess)
	if detail != "" {
		detail = adminErrorDetail(detail)
	}
	return requestLogWrite{id, requestID(ctx), key.userID, key.keyID, channelID, channelKeyID, key.groupID, model,
		status, prompt, completion, total, d.Milliseconds(), firstToken, code, info.ip, info.userAgent, detail,
		access.Covered, truncateRunes(info.path, 2048), truncateRunes(upstreamPathFromContext(ctx), 2048)}
}

func (s *Service) writeRequestLog(ctx context.Context, entry requestLogWrite) {
	if entry == nil || s.db == nil {
		return
	}
	logCtx, cancel := detach(ctx, settlementTimeout)
	defer cancel()
	if _, err := s.db.Exec(logCtx, insertRequestLog, entry...); err != nil {
		log.Printf("logRequest failed: %v", err)
	}
}

func (s *Service) writeWalletSettlement(ctx context.Context, userID string, entry requestLogWrite, query string, args ...any) (pgconn.CommandTag, error) {
	if acquired, err := s.settlementWrites.acquire(ctx, userID); err != nil {
		s.writeRequestLog(ctx, entry)
		return pgconn.CommandTag{}, err
	} else if acquired {
		defer s.settlementWrites.release(userID)
	}
	if entry != nil {
		if s.takeSettlementSlot(ctx) {
			defer func() { <-s.settlementSlots }()
		}
		var batch pgx.Batch
		batch.Queue(insertRequestLog, entry...)
		batch.Queue(query, args...)
		results := s.db.SendBatch(ctx, &batch)
		_, logErr := results.Exec()
		tag, settleErr := results.Exec()
		closeErr := results.Close()
		if logErr == nil && settleErr == nil && closeErr == nil {
			return tag, nil
		}
		s.writeRequestLog(ctx, entry)
	}
	return s.db.Exec(ctx, query, args...)
}

func (s *Service) takeSettlementSlot(ctx context.Context) bool {
	if s.settlementSlots == nil {
		return false
	}
	select {
	case s.settlementSlots <- struct{}{}:
		return true
	default:
	}
	timer := time.NewTimer(settlementQueueGrace)
	defer timer.Stop()
	select {
	case s.settlementSlots <- struct{}{}:
		return true
	case <-timer.C:
		return false
	case <-ctx.Done():
		return false
	}
}
