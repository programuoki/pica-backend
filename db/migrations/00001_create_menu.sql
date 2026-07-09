-- +goose Up
CREATE TABLE menu_items (
                            id          INTEGER PRIMARY KEY AUTOINCREMENT,
                            name        TEXT    NOT NULL,
                            description TEXT    NOT NULL,
                            price_cents INTEGER NOT NULL,
                            category    TEXT    NOT NULL,
                            image_url   TEXT
);

-- +goose Down
DROP TABLE menu_items;