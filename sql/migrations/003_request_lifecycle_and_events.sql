alter table environment_requests
    add column if not exists approval_comment text not null default '',
    add column if not exists delete_requested_at timestamptz null,
    add column if not exists deleted_at timestamptz null,
    add column if not exists suspended_at timestamptz null;

create table if not exists environment_request_events (
    id bigserial primary key,
    request_id text not null references environment_requests(id) on delete cascade,
    type text not null,
    message text not null,
    actor text not null default '',
    metadata jsonb not null default '{}'::jsonb,
    created_at timestamptz not null
);

create index if not exists environment_request_events_request_id_idx on environment_request_events(request_id, id);
