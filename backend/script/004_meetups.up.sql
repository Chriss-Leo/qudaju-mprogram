BEGIN;
CREATE TABLE IF NOT EXISTS public.meetup (
 id TEXT PRIMARY KEY,
 owner_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 request_id TEXT NOT NULL,
 title TEXT NOT NULL, body TEXT NOT NULL, category TEXT NOT NULL,
 tags JSONB NOT NULL, pictures JSONB NOT NULL,
 starts_at TIMESTAMPTZ NOT NULL, ends_at TIMESTAMPTZ NOT NULL,
 deadline TIMESTAMPTZ NOT NULL, area TEXT NOT NULL, meeting TEXT NOT NULL,
 capacity INTEGER NOT NULL CHECK(capacity > 0),
 review BOOLEAN NOT NULL, fee_cents BIGINT NOT NULL CHECK(fee_cents >= 0),
 usage TEXT NOT NULL, cancelled BOOLEAN NOT NULL DEFAULT false,
 revision INTEGER NOT NULL DEFAULT 1,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(owner_id,request_id), CHECK(deadline <= starts_at AND starts_at < ends_at)
);
CREATE INDEX IF NOT EXISTS meetup_feed ON public.meetup(created_at DESC) WHERE NOT cancelled;
CREATE TABLE IF NOT EXISTS public.meetup_image (
 name TEXT PRIMARY KEY, owner_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 meetup_id TEXT REFERENCES public.meetup(id), created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS meetup_image_post ON public.meetup_image(meetup_id);
CREATE TABLE IF NOT EXISTS public.meetup_registration (
 meetup_id TEXT NOT NULL REFERENCES public.meetup(id),
 user_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 note TEXT NOT NULL, status TEXT NOT NULL CHECK(status IN ('review','joined','payment','rejected','withdrawn')),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY(meetup_id,user_id)
);
CREATE INDEX IF NOT EXISTS meetup_registration_user ON public.meetup_registration(user_id);
INSERT INTO public.base_language(code,en,zh) VALUES
 ('meetup_invalid','Check event details and photos','请检查活动信息、时间和图片'),
 ('meetup_conflict','Event or application changed, closed or full','活动或报名状态已变化、已截止或名额已满，请刷新'),
 ('meetup_unavailable','Event unavailable or access denied','活动不存在或无权操作'),
 ('meetup_failed','Unable to save or read events','活动服务暂时不可用，请稍后重试')
ON CONFLICT(code) DO NOTHING;
COMMIT;
