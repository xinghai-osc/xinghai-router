alter table request_logs add column if not exists request_path text not null default '';
alter table request_logs add column if not exists upstream_path text not null default '';
