create table if not exists widgets (
    id text primary key,
    name text not null,
    created_at timestamptz not null default now()
);
