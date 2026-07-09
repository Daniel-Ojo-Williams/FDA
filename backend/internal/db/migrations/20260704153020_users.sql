-- migrate:up
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TYPE user_role AS ENUM('DRIVER', 'RESTAURANT_OWNER', 'CUSTOMER');

CREATE TABLE users (
    id varchar primary key default gen_random_uuid(),
    first_name varchar not null,
    last_name varchar not null,
    email citext not null unique,
    password varchar not null,
    role user_role not null default 'CUSTOMER',
    push_token text,
    is_online boolean default false,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

CREATE OR REPLACE FUNCTION inject_users_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE users
    SET updated_at = now()
    WHERE users.id = NEW.id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER inject_users_updated_at
AFTER UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION inject_users_updated_at();

-- migrate:down
DROP FUNCTION IF EXISTS inject_users_updated_at();
DROP TRIGGER IF EXISTS inject_users_updated_at ON users;
DROP TYPE user_role;
DROP TABLE users;