-- Accounts and the tables behind sign-in. Only the Go service (admin secret) ever touches
-- passwords and tokens: no Hasura role is granted access to them (see metadata).

create table public.users (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  email text not null,
  -- bcrypt hash, never the password itself
  password text not null,
  role text not null default 'user',
  created_at timestamptz not null default now(),
  constraint users_name_length check (char_length(name) between 3 and 50),
  -- The service lowercases and trims emails; the database refuses anything else, so
  -- "A@x.co" and "a@x.co" can never become two accounts.
  constraint users_email_lowercase check (email = lower(btrim(email)) and char_length(email) <= 254),
  constraint users_email_key unique (email),
  constraint users_role_known check (role in ('user', 'admin'))
);

-- SHA-256 hashes of refresh tokens (single use, rotated on every refresh).
create table public.refresh_tokens (
  id bigint generated always as identity primary key,
  user_id uuid not null references public.users (id) on delete cascade,
  token text not null,
  expires_at timestamptz not null,
  created_at timestamptz not null default now(),
  constraint refresh_tokens_token_key unique (token)
);
create index refresh_tokens_user_id_idx on public.refresh_tokens (user_id);
create index refresh_tokens_expires_at_idx on public.refresh_tokens (expires_at);

-- SHA-256 hashes of password-reset tokens (single use, one hour).
create table public.reset_requests (
  id bigint generated always as identity primary key,
  user_id uuid not null references public.users (id) on delete cascade,
  token text not null,
  expiration_time timestamptz not null,
  created_at timestamptz not null default now(),
  constraint reset_requests_token_key unique (token)
);
create index reset_requests_user_id_idx on public.reset_requests (user_id);
