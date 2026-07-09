-- +goose Up
INSERT INTO menu_items (name, description, price_cents, category, image_url) VALUES
                                                                                 ('Margherita',       'Tomato, mozzarella, basil',     850,  'Pizza',   NULL),
                                                                                 ('Pepperoni',        'Pepperoni, mozzarella, tomato', 990,  'Pizza',   NULL),
                                                                                 ('Quattro Formaggi', 'Four cheeses',                  1050, 'Pizza',   NULL),
                                                                                 ('Coca-Cola',        '0.5L',                          200,  'Drinks',  NULL),
                                                                                 ('Tiramisu',         'Classic Italian dessert',       450,  'Dessert', NULL);

-- +goose Down
DELETE FROM menu_items;