-- migrate:up
CREATE TABLE restaurants (
    id varchar primary key default gen_random_uuid(),
    owner_id varchar references users (id),
    name varchar not null,
    description text not null,
    image_url text,
    address text not null,
    cuisine_type text not null,
    is_open boolean default false,
    rating int default 0,
    created_at timestamptz default now(),
    updated_at timestamptz default now()
);

CREATE OR REPLACE FUNCTION inject_restaurants_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE restaurants
    SET updated_at = now()
    WHERE restaurants.id = NEW.id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER inject_restaurants_updated_at
AFTER UPDATE ON restaurants
FOR EACH ROW
EXECUTE FUNCTION inject_restaurants_updated_at();

-- migrate:down
DROP TRIGGER IF EXISTS inject_restaurants_updated_at ON restaurants;
DROP FUNCTION IF EXISTS inject_restaurants_updated_at();
DROP TABLE restaurants;