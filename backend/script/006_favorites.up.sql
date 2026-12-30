BEGIN;
CREATE TABLE IF NOT EXISTS public.meetup_favorite (
 user_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 meetup_id TEXT NOT NULL REFERENCES public.meetup(id) ON DELETE CASCADE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 PRIMARY KEY(user_id,meetup_id)
);
CREATE INDEX IF NOT EXISTS meetup_favorite_recent ON public.meetup_favorite(user_id,created_at DESC,meetup_id DESC);
CREATE INDEX IF NOT EXISTS meetup_public_host ON public.meetup(owner_id) WHERE NOT cancelled;
COMMIT;
