BEGIN;
CREATE TABLE IF NOT EXISTS public.chat_thread (
 id TEXT PRIMARY KEY,
 meetup_id TEXT NOT NULL REFERENCES public.meetup(id),
 host_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 guest_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 note TEXT NOT NULL CHECK (char_length(note) BETWEEN 1 AND 120),
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','accepted','rejected')),
 closed BOOLEAN NOT NULL DEFAULT false,
 seen BOOLEAN NOT NULL DEFAULT false,
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK(host_id<>guest_id),
 FOREIGN KEY(meetup_id,guest_id) REFERENCES public.meetup_registration(meetup_id,user_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS chat_one_per_registration ON public.chat_thread(meetup_id,guest_id) WHERE NOT closed;
CREATE INDEX IF NOT EXISTS chat_host ON public.chat_thread(host_id,updated_at DESC);
CREATE INDEX IF NOT EXISTS chat_guest ON public.chat_thread(guest_id,updated_at DESC);
CREATE TABLE IF NOT EXISTS public.chat_message (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 thread_id TEXT NOT NULL REFERENCES public.chat_thread(id),
 sender_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 client_id TEXT NOT NULL,
 body TEXT NOT NULL CHECK(char_length(body) BETWEEN 1 AND 500),
 seen BOOLEAN NOT NULL DEFAULT false,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(thread_id,sender_id,client_id)
);
CREATE INDEX IF NOT EXISTS chat_messages_order ON public.chat_message(thread_id,id);
CREATE TABLE IF NOT EXISTS public.meetup_notice (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id BIGINT NOT NULL REFERENCES public.auth_user(id),
 meetup_id TEXT NOT NULL REFERENCES public.meetup(id),
 body TEXT NOT NULL, seen BOOLEAN NOT NULL DEFAULT false,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS meetup_notice_user ON public.meetup_notice(user_id,id DESC);
CREATE TABLE IF NOT EXISTS public.chat_block (
 user_id BIGINT REFERENCES public.auth_user(id), peer_id BIGINT REFERENCES public.auth_user(id),
 PRIMARY KEY(user_id,peer_id)
);
CREATE TABLE IF NOT EXISTS public.chat_report (
 thread_id TEXT REFERENCES public.chat_thread(id),
 reporter_id BIGINT REFERENCES public.auth_user(id),
 reason TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 PRIMARY KEY(thread_id,reporter_id)
);
INSERT INTO public.base_language(code,en,zh) VALUES
 ('chat_closed','Invitation or chat unavailable','邀请已处理或会话已关闭'),
 ('chat_invalid','Invalid message or invitation','请检查邀请或消息内容'),
 ('chat_failed','Chat temporarily unavailable','消息服务暂不可用')
ON CONFLICT(code) DO NOTHING;
COMMIT;
