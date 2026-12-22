alter table channels add column if not exists proxy_url text not null default '';
alter table channels add column if not exists proxy_username text not null default '';
alter table channels add column if not exists proxy_password_encrypted text not null default '';
