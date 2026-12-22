do $$
declare
  update_columns text;
  old_columns text;
  new_columns text;
begin
  select string_agg(format('%I', col), ', '),
    string_agg(format('old.%I', col), ', '),
    string_agg(format('new.%I', col), ', ')
  into update_columns, old_columns, new_columns
  from unnest(array[
    'id', 'name', 'base_url', 'api_key', 'models', 'enabled', 'priority', 'weight',
    'provider', 'auto_disabled', 'key_type', 'upstream_path', 'upstream_format',
    'request_overrides', 'ua_pool', 'user_id', 'max_concurrency',
    'proxy_url', 'proxy_username', 'proxy_password_encrypted'
  ]) as col;

  execute 'drop trigger if exists config_invalidation_update on channels';
  execute format(
    'create trigger config_invalidation_update after update of %s on channels for each row when ((%s) is distinct from (%s)) execute function notify_config_invalidation()',
    update_columns, old_columns, new_columns
  );
end;
$$;
