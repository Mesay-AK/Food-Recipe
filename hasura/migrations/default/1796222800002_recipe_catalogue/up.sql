-- Categories, recipes and everything a recipe is made of.

create extension if not exists pg_trgm; -- fast "title contains ..." search

create table public.categories (
  id integer generated always as identity primary key,
  name text not null,
  slug text not null,
  description text not null default '',
  created_at timestamptz not null default now(),
  constraint categories_name_key unique (name),
  constraint categories_slug_key unique (slug),
  constraint categories_slug_format check (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);

create table public.recipes (
  id integer generated always as identity primary key,
  user_id uuid not null references public.users (id) on delete cascade,
  category_id integer references public.categories (id) on delete set null,
  title text not null,
  description text not null default '',
  prep_minutes integer not null default 0,
  cook_minutes integer not null default 0,
  -- Generated property: always prep + cook, can never drift.
  total_minutes integer generated always as (prep_minutes + cook_minutes) stored,
  servings integer not null default 1,
  calories integer,
  difficulty text not null default 'easy',
  -- Decimal ETB. NULL or 0 means free.
  price numeric(12, 2),
  -- Maintained by a trigger from the ratings table (see the functions migration).
  rating_average numeric(3, 2),
  rating_count integer not null default 0,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  constraint recipes_title_length check (char_length(btrim(title)) between 1 and 150),
  constraint recipes_description_length check (char_length(description) <= 5000),
  constraint recipes_prep_nonnegative check (prep_minutes >= 0),
  constraint recipes_cook_nonnegative check (cook_minutes >= 0),
  constraint recipes_servings_positive check (servings >= 1),
  constraint recipes_calories_nonnegative check (calories is null or calories >= 0),
  constraint recipes_difficulty_known check (difficulty in ('easy', 'medium', 'hard')),
  constraint recipes_price_nonnegative check (price is null or price >= 0),
  constraint recipes_rating_range check (rating_average is null or rating_average between 0 and 5),
  constraint recipes_rating_count_nonnegative check (rating_count >= 0)
);
create index recipes_user_id_idx on public.recipes (user_id);
create index recipes_category_id_idx on public.recipes (category_id);
create index recipes_created_at_idx on public.recipes (created_at desc);
create index recipes_total_minutes_idx on public.recipes (total_minutes);
create index recipes_title_trgm_idx on public.recipes using gin (title gin_trgm_ops);

-- Photos. The URL points at Cloudinary; the Go service owns creating and deleting them.
create table public.recipe_images (
  id integer generated always as identity primary key,
  recipe_id integer not null references public.recipes (id) on delete cascade,
  image_url text not null,
  is_featured boolean not null default false,
  created_at timestamptz not null default now(),
  constraint recipe_images_url_https check (image_url like 'https://%')
);
create index recipe_images_recipe_id_idx on public.recipe_images (recipe_id);

-- Method steps: their own table, ordered by position.
create table public.recipe_steps (
  id integer generated always as identity primary key,
  recipe_id integer not null references public.recipes (id) on delete cascade,
  position integer not null,
  instruction text not null,
  duration_minutes integer,
  constraint recipe_steps_position_positive check (position >= 1),
  constraint recipe_steps_instruction_present check (char_length(btrim(instruction)) > 0),
  constraint recipe_steps_duration_nonnegative check (duration_minutes is null or duration_minutes >= 0),
  -- Deferred so steps can be re-ordered inside one transaction without tripping over each other.
  constraint recipe_steps_position_key unique (recipe_id, position) deferrable initially deferred
);

-- Ingredients: their own table, ordered by position.
create table public.recipe_ingredients (
  id integer generated always as identity primary key,
  recipe_id integer not null references public.recipes (id) on delete cascade,
  position integer not null,
  name text not null,
  -- NULL for "to taste"; those are never scaled.
  quantity numeric(10, 3),
  unit text,
  note text,
  constraint recipe_ingredients_position_positive check (position >= 1),
  constraint recipe_ingredients_name_present check (char_length(btrim(name)) between 1 and 200),
  constraint recipe_ingredients_quantity_positive check (quantity is null or quantity > 0),
  constraint recipe_ingredients_position_key unique (recipe_id, position) deferrable initially deferred
);
-- "Recipes containing X" filter.
create index recipe_ingredients_name_idx on public.recipe_ingredients (lower(name));
create index recipe_ingredients_name_trgm_idx on public.recipe_ingredients using gin (name gin_trgm_ops);

-- Dietary and style tags (vegan, spicy, ...), shown as filter pills.
create table public.recipe_tags (
  recipe_id integer not null references public.recipes (id) on delete cascade,
  tag text not null,
  primary key (recipe_id, tag),
  constraint recipe_tags_format check (tag ~ '^[a-z0-9]+(-[a-z0-9]+)*$' and char_length(tag) <= 30)
);
create index recipe_tags_tag_idx on public.recipe_tags (tag);
