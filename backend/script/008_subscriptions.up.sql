BEGIN;
CREATE TABLE IF NOT EXISTS public.wechat_subscription (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 meetup_id TEXT NOT NULL REFERENCES public.meetup(id),
 topic TEXT NOT NULL CHECK(topic IN ('application','review','cancel','start','invite')),
 template_id TEXT NOT NULL,
 request_id TEXT NOT NULL,
 state TEXT NOT NULL DEFAULT 'waiting' CHECK(state IN ('waiting','queued','sending','sent','failed','skipped','unknown')),
 event_value TEXT NOT NULL DEFAULT '',
 attempts INTEGER NOT NULL DEFAULT 0,
 next_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 error_code INTEGER,
 UNIQUE(user_id,request_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS subscription_active ON public.wechat_subscription(meetup_id,user_id,topic)
 WHERE state IN ('waiting','queued','sending');
CREATE INDEX IF NOT EXISTS subscription_due ON public.wechat_subscription(next_at,id) WHERE state='queued';
CREATE INDEX IF NOT EXISTS subscription_user ON public.wechat_subscription(user_id) WHERE state IN ('waiting','queued','sending');
COMMIT;
