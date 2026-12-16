-- Enterprise fork (CUinspace233/multica), fork migration 90005.
-- Drops the runtime-mutable signup allowlist table.
--
-- The table backed the admin console's "Access control" tab, a fork-only
-- reimplementation of what upstream already ships: ALLOWED_EMAILS,
-- ALLOWED_EMAIL_DOMAINS and ALLOW_SIGNUP gate registration, and a pending
-- workspace invitation lets someone register regardless. The fork version
-- was less flexible than those (it blocked invited people who were not on
-- the list), so it was removed and the list now lives in the environment.
--
-- The table was created by a migration that no longer exists (it was numbered
-- 166, 227, 275, 435, 2002 and finally 90002). IF EXISTS keeps this a no-op on
-- a database that never had it.

DROP TABLE IF EXISTS runtime_allowlist;
