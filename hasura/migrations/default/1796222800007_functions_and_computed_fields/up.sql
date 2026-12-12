-- SQL functions that Hasura turns into GraphQL: computed fields (extra, per-row fields on
-- a table) and query functions (search, related recipes). They are STABLE so Hasura may
-- expose them as queries, and they take Hasura's `hasura_session` where the answer depends
-- on who is asking.

-- The caller's user id from the JWT, or NULL when anonymous.
create function public.session_user_id(hasura_session json) returns uuid
language sql immutable as $$
  select nullif(hasura_session ->> 'x-hasura-user-id', '')::uuid;
$$;

-- ---- computed fields: recipes ----------------------------------------------------------

create function public.recipe_like_count(recipe public.recipes) returns integer
language sql stable as $$
  select count(*)::integer from public.likes where recipe_id = recipe.id;
$$;

create function public.recipe_comment_count(recipe public.recipes) returns integer
language sql stable as $$
  select count(*)::integer from public.comments where recipe_id = recipe.id;
$$;

-- One field for a card's thumbnail instead of loading every photo.
create function public.recipe_featured_image_url(recipe public.recipes) returns text
language sql stable as $$
  select image_url from public.recipe_images
   where recipe_id = recipe.id
   order by is_featured desc, id
   limit 1;
$$;

create function public.recipe_is_liked_by_me(recipe public.recipes, hasura_session json) returns boolean
language sql stable as $$
  select exists (
    select 1 from public.likes
     where recipe_id = recipe.id and user_id = public.session_user_id(hasura_session)
  );
$$;

create function public.recipe_is_bookmarked_by_me(recipe public.recipes, hasura_session json) returns boolean
language sql stable as $$
  select exists (
    select 1 from public.bookmarks
     where recipe_id = recipe.id and user_id = public.session_user_id(hasura_session)
  );
$$;

-- The caller's own star rating, NULL when they have not rated it (or are anonymous).
create function public.recipe_my_rating(recipe public.recipes, hasura_session json) returns smallint
language sql stable as $$
  select rating from public.ratings
   where recipe_id = recipe.id and user_id = public.session_user_id(hasura_session);
$$;

-- Can the caller read this recipe's method and ingredients? The same rule the
-- permissions enforce (free, own, or bought), exposed so the UI can show a paywall
-- without a second query.
create function public.recipe_is_unlocked(recipe public.recipes, hasura_session json) returns boolean
language sql stable as $$
  -- coalesce: for an anonymous caller session_user_id is NULL, and "false OR NULL" is NULL,
  -- which would come back as null instead of false.
  select coalesce(recipe.price, 0) = 0
      or coalesce(recipe.user_id = public.session_user_id(hasura_session), false)
      or exists (
        select 1 from public.purchases p
         where p.recipe_id = recipe.id and p.status = 'success'
           and p.user_id = public.session_user_id(hasura_session)
      );
$$;

-- ---- computed fields: users ------------------------------------------------------------

create function public.user_recipe_count(u public.users) returns integer
language sql stable as $$
  select count(*)::integer from public.recipes where user_id = u.id;
$$;

-- ---- query functions -------------------------------------------------------------------

-- Search by title, description or ingredient, best match first. Ingredients are only
-- searched on recipes the caller may read in full, so a premium recipe's ingredient list
-- cannot be probed by searching for it.
create function public.search_recipes(search text, hasura_session json)
returns setof public.recipes
language sql stable as $$
  with q as (
    select btrim(search) as raw,
           '%' || replace(replace(replace(btrim(search), '\', '\\'), '%', '\%'), '_', '\_') || '%' as pattern
  )
  select r.*
    from public.recipes r, q
   where q.raw <> ''
     and (
       r.title ilike q.pattern
       or r.description ilike q.pattern
       or similarity(r.title, q.raw) > 0.3
       or (
         public.recipe_is_unlocked(r, hasura_session)
         and exists (
           select 1 from public.recipe_ingredients i
            where i.recipe_id = r.id and i.name ilike q.pattern
         )
       )
     )
   order by (r.title ilike q.pattern) desc,
            similarity(r.title, q.raw) desc,
            r.rating_average desc nulls last,
            r.id desc;
$$;

-- "More like this": same category first, then the most shared tags, then the best rated.
create function public.related_recipes(for_recipe integer)
returns setof public.recipes
language sql stable as $$
  select r.*
    from public.recipes r
   where r.id <> for_recipe
   order by (r.category_id is not null
             and r.category_id = (select category_id from public.recipes where id = for_recipe)) desc,
            (select count(*)
               from public.recipe_tags a
               join public.recipe_tags b on b.tag = a.tag
              where a.recipe_id = r.id and b.recipe_id = for_recipe) desc,
            r.rating_average desc nulls last,
            r.id desc;
$$;
