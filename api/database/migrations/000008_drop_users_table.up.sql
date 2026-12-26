-- +migrate Up
-- The app has no login, so the users table of the boilerplate is not needed.
DROP TABLE IF EXISTS users;
