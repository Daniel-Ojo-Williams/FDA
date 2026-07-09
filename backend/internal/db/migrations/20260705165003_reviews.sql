-- migrate:up
CREATE TABLE reviews (
    id varchar primary key default gen_random_uuid(),
    customer_id varchar references users (id),
    restaurant_id varchar references restaurants (id),
    driver_id varchar references users (id),
    order_id varchar references orders (id),
    driver_rating int,
    restaurant_rating int not null,
    comment text,
    created_at timestamptz default now()
)

-- migrate:down
DROP TABLE reviews;

