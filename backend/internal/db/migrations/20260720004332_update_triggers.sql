-- migrate:up
CREATE OR REPLACE TRIGGER inject_restaurants_updated_at
BEFORE UPDATE ON restaurants
FOR EACH ROW
EXECUTE FUNCTION inject_restaurants_updated_at();

CREATE OR REPLACE TRIGGER inject_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION inject_users_updated_at();

CREATE OR REPLACE TRIGGER inject_menu_items_updated_at
BEFORE UPDATE ON menu_items
FOR EACH ROW
EXECUTE FUNCTION inject_menu_items_updated_at();
-- migrate:down

