-- +goose Up
UPDATE menu_items SET image_url = 'https://images.unsplash.com/photo-1574071318508-1cdbab80d002?w=400' WHERE name = 'Margherita';
UPDATE menu_items SET image_url = 'https://images.unsplash.com/photo-1628840042765-356cda07504e?w=400' WHERE name = 'Pepperoni';
UPDATE menu_items SET image_url = 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=400' WHERE name = 'Quattro Formaggi';
UPDATE menu_items SET image_url = 'https://images.unsplash.com/photo-1554866585-cd94860890b7?w=400' WHERE name = 'Coca-Cola';
UPDATE menu_items SET image_url = 'https://images.unsplash.com/photo-1571877227200-a0d98ea607e9?w=400' WHERE name = 'Tiramisu';

-- +goose Down
UPDATE menu_items SET image_url = NULL;