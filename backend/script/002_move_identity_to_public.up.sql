-- Pass both original schema names to psql. Fail before any DDL if omitted.
\set ON_ERROR_STOP on
-- Preserve existing rows, indexes and the owned identity sequence; never DROP CASCADE.
BEGIN;
SET LOCAL lock_timeout = '5s';
ALTER TABLE :"identity_schema".auth_user SET SCHEMA public;
ALTER TABLE :"base_schema".base_language SET SCHEMA public;
DROP SCHEMA :"identity_schema";
DROP SCHEMA :"base_schema";
COMMIT;
