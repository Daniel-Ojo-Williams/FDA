-- migrate:up
CREATE TYPE order_status AS ENUM('PENDING', 'CONFIRMED', 'PREPARING', 'READY', 'PICKED_UP', 'DELIVERED', 'CANCELLED');

CREATE TABLE orders (
    id varchar primary key default gen_random_uuid(),
    customer_id varchar not null references users (id),
    restaurant_id varchar not null references restaurants (id),
    driver_id varchar not null references users (id),
    status order_status default 'PENDING',
    total_amount numeric not null,
    delivery_address text not null,
    transaction_reference text not null,
    created_at timestamptz default now(),
    updated_at timestamptz default now()
);

CREATE TABLE order_items (
    id varchar primary key default gen_random_uuid(),
    order_id varchar references orders (id),
    menu_item_id varchar references menu_items (id) on delete set null,
    quantity int not null,
    unit_price numeric not null,
    created_at timestamptz default now()
);

-- migrate:down
DROP TABLE order_items;
DROP TABLE orders;
DROP TYPE order_status;
