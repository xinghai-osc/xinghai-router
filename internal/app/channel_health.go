package app

import "context"

type channelTouch struct {
	channelID int64
	keyID     string
}

func (s *Service) refreshChannelHealth(ctx context.Context, touch channelTouch) error {
	var routingChanged bool
	err := s.db.QueryRow(ctx, `with key_health as (
		update channel_api_keys set failure_count=0,last_error=null,last_checked_at=now()
		where channel_id=$1 and id=nullif($2,'')::uuid
		and (failure_count<>0 or last_error is not null or last_checked_at is null or last_checked_at < now()-interval '30 seconds')
	), previous as (
		select id,cooldown_until is not null or auto_disabled as reroute from channels
		where id=$1 and (failure_count<>0 or cooldown_until is not null or last_error is not null or last_checked_at is null or last_checked_at < now()-interval '30 seconds')
		for no key update
	)
	update channels c set failure_count=0,cooldown_until=null,last_error=null,last_checked_at=now(),updated_at=now(),
		enabled=case when auto_disabled then true else enabled end,auto_disabled=false,
		disabled_reason=case when auto_disabled then '' else disabled_reason end
	from previous where c.id=previous.id returning previous.reroute`, touch.channelID, touch.keyID).Scan(&routingChanged)
	if isNoRows(err) {
		return nil
	}
	if err == nil && routingChanged {
		s.invalidateChannels()
	}
	return err
}
