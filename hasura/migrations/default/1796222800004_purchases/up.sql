-- Recipe purchases. Written only by the Go service (pending -> success | failed); no
-- Hasura role can insert or update them, because that would bypass payment entirely.

create table public.purchases (
  id integer generated always as identity primary key,
  -- Purchase history is kept: a buyer or a recipe with purchases cannot simply be deleted.
  user_id uuid not null references public.users (id) on delete restrict,
  recipe_id integer not null references public.recipes (id) on delete restrict,
  amount numeric(12, 2) not null,
  status text not null default 'pending',
  -- Our reference shared with the payment provider.
  tx_ref text not null,
  created_at timestamptz not null default now(),
  constraint purchases_amount_positive check (amount > 0),
  constraint purchases_status_known check (status in ('pending', 'success', 'failed')),
  constraint purchases_tx_ref_key unique (tx_ref)
);
create index purchases_user_recipe_status_idx on public.purchases (user_id, recipe_id, status);
create index purchases_recipe_id_idx on public.purchases (recipe_id);
