-- Rules that must hold no matter which client (Hasura, the Go service, a psql session)
-- writes the data. Triggers keep derived data in step so nobody has to remember to.

-- ---------------------------------------------------------------------------------------
-- updated_at: touched whenever a row's own content changes.
-- ---------------------------------------------------------------------------------------
create function public.set_updated_at() returns trigger
language plpgsql as $$
begin
  new.updated_at = now();
  return new;
end;
$$;

-- For recipes the rating columns are derived (see below). A new rating is not an edit of
-- the recipe, so it must not move updated_at. total_minutes is excluded too: generated
-- columns are computed AFTER BEFORE-triggers run, so inside this trigger NEW.total_minutes
-- is not yet filled in and would always look "changed".
create function public.recipes_set_updated_at() returns trigger
language plpgsql as $$
begin
  if (to_jsonb(new) - array['updated_at', 'rating_average', 'rating_count', 'total_minutes'])
     is distinct from (to_jsonb(old) - array['updated_at', 'rating_average', 'rating_count', 'total_minutes']) then
    new.updated_at = now();
  end if;
  return new;
end;
$$;

create trigger recipes_set_updated_at before update on public.recipes
  for each row execute function public.recipes_set_updated_at();
create trigger comments_set_updated_at before update on public.comments
  for each row execute function public.set_updated_at();
create trigger ratings_set_updated_at before update on public.ratings
  for each row execute function public.set_updated_at();

-- ---------------------------------------------------------------------------------------
-- Ratings: keep recipes.rating_average / rating_count in step with the ratings table.
-- ---------------------------------------------------------------------------------------
create function public.refresh_recipe_rating(p_recipe_id integer) returns void
language sql as $$
  update public.recipes r
     set rating_count = s.cnt,
         rating_average = s.average
    from (
      select count(*)::integer as cnt, round(avg(rating)::numeric, 2) as average
        from public.ratings
       where recipe_id = p_recipe_id
    ) s
   where r.id = p_recipe_id;
$$;

create function public.ratings_refresh_recipe() returns trigger
language plpgsql as $$
begin
  if tg_op in ('UPDATE', 'DELETE') then
    perform public.refresh_recipe_rating(old.recipe_id);
  end if;
  if tg_op in ('INSERT', 'UPDATE') and (tg_op = 'INSERT' or new.recipe_id <> old.recipe_id) then
    perform public.refresh_recipe_rating(new.recipe_id);
  end if;
  return null;
end;
$$;

create trigger ratings_refresh_recipe after insert or update or delete on public.ratings
  for each row execute function public.ratings_refresh_recipe();

-- ---------------------------------------------------------------------------------------
-- Photos: a recipe with photos has exactly one featured (cover) photo.
--  * marking a photo featured un-features the others,
--  * the first photo of a recipe becomes the cover,
--  * deleting the cover promotes the oldest remaining photo.
-- pg_trigger_depth() stops the trigger's own updates from re-triggering it.
-- ---------------------------------------------------------------------------------------
create function public.recipe_images_single_featured() returns trigger
language plpgsql as $$
begin
  if pg_trigger_depth() > 1 then
    return null;
  end if;

  if tg_op = 'DELETE' then
    if old.is_featured and not exists (
      select 1 from public.recipe_images where recipe_id = old.recipe_id and is_featured
    ) then
      update public.recipe_images set is_featured = true
       where id = (select id from public.recipe_images where recipe_id = old.recipe_id order by id limit 1);
    end if;
    return null;
  end if;

  if new.is_featured then
    update public.recipe_images set is_featured = false
     where recipe_id = new.recipe_id and id <> new.id and is_featured;
  elsif not exists (
    select 1 from public.recipe_images where recipe_id = new.recipe_id and is_featured
  ) then
    update public.recipe_images set is_featured = true where id = new.id;
  end if;
  return null;
end;
$$;

create trigger recipe_images_single_featured
  after insert or update of is_featured or delete on public.recipe_images
  for each row execute function public.recipe_images_single_featured();
