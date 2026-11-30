alter table site_settings
    add column if not exists frontend_version text not null default 'v2'
    check (frontend_version in ('v1', 'v2'));
