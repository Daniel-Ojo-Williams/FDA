-- migrate:up
CREATE TABLE menu_categories (
    id varchar primary key default gen_random_uuid(),
    name varchar not null,
    restaurant_id varchar references restaurants (id),
    created_at timestamptz default now()
);

CREATE TABLE menu_items (
    id varchar primary key default gen_random_uuid(),
    category_id varchar references menu_categories (id),
    restaurant_id varchar references restaurants (id),
    name varchar not null,
    description text,
    price numeric,
    image_url text,
    is_available boolean default true,
    created_at timestamptz default now(),
    updated_at timestamptz default now()
);

CREATE OR REPLACE FUNCTION inject_menu_items_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE menu_items
    SET updated_at = now()
    WHERE menu_items.id = NEW.id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER inject_menu_items_updated_at
AFTER UPDATE ON menu_items
FOR EACH ROW
EXECUTE FUNCTION inject_menu_items_updated_at();

-- migrate:down
DROP TRIGGER inject_menu_items_updated_at;
DROP FUNCTION inject_menu_items_updated_at();
DROP TABLE menu_items;
DROP TABLE menu_categories;

