-- What signed-in users do with other people's recipes.

create table public.likes (
  user_id uuid not null references public.users (id) on delete cascade,
  recipe_id integer not null references public.recipes (id) on delete cascade,
  created_at timestamptz not null default now(),
  primary key (user_id, recipe_id)
);
create index likes_recipe_id_idx on public.likes (recipe_id);

create table public.bookmarks (
  user_id uuid not null references public.users (id) on delete cascade,
  recipe_id integer not null references public.recipes (id) on delete cascade,
  created_at timestamptz not null default now(),
  primary key (user_id, recipe_id)
);
create index bookmarks_recipe_id_idx on public.bookmarks (recipe_id);

create table public.comments (
  id integer generated always as identity primary key,
  recipe_id integer not null references public.recipes (id) on delete cascade,
  user_id uuid not null references public.users (id) on delete cascade,
  body text not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  constraint comments_body_length check (char_length(btrim(body)) between 1 and 2000)
);
create index comments_recipe_id_created_at_idx on public.comments (recipe_id, created_at);

-- One rating (1-5 stars) per user per recipe; rating again replaces the old one.
create table public.ratings (
  user_id uuid not null references public.users (id) on delete cascade,
  recipe_id integer not null references public.recipes (id) on delete cascade,
  rating smallint not null,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  primary key (user_id, recipe_id),
  constraint ratings_range check (rating between 1 and 5)
);
create index ratings_recipe_id_idx on public.ratings (recipe_id);
