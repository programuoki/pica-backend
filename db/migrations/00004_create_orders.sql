-- +goose Up
CREATE TABLE orders (
                        id          INTEGER PRIMARY KEY AUTOINCREMENT,
                        user_id     INTEGER NOT NULL,
                        total_cents INTEGER NOT NULL,
                        status      TEXT    NOT NULL DEFAULT 'pending',
                        created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                        FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE order_items (
                             id            INTEGER PRIMARY KEY AUTOINCREMENT,
                             order_id      INTEGER NOT NULL,
                             menu_item_id  INTEGER NOT NULL,
                             name          TEXT    NOT NULL,      -- snapshot the name + price at order time
                             price_cents   INTEGER NOT NULL,      -- (so history is correct even if menu changes later)
                             quantity      INTEGER NOT NULL,
                             FOREIGN KEY (order_id) REFERENCES orders(id)
);

-- +goose Down
DROP TABLE order_items;
DROP TABLE orders;