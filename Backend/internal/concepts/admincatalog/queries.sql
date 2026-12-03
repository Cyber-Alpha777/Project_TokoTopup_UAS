-- name: CreateGame :one
INSERT INTO games (name, publisher, platform, image_url, id_label, zone_label, popular)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: GetGame :one
SELECT * FROM games WHERE id = $1;

-- name: GetGameByName :one
SELECT * FROM games WHERE name = $1;

-- name: ListActiveGames :many
SELECT * FROM games WHERE active = TRUE ORDER BY name;

-- name: ListAllGames :many
SELECT * FROM games ORDER BY name;

-- name: ListGamesByIDs :many
SELECT * FROM games WHERE id = ANY(sqlc.arg('ids')::bigint[]);

-- name: DeactivateGame :one
UPDATE games SET active = FALSE WHERE id = $1 RETURNING *;

-- name: ActivateGame :one
UPDATE games SET active = TRUE WHERE id = $1 RETURNING *;

-- name: CreateProduct :one
INSERT INTO products (game_id, label, price, category, old_price)
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetProduct :one
SELECT * FROM products WHERE id = $1;

-- name: ListActiveProductsByGame :many
SELECT * FROM products WHERE game_id = $1 AND active = TRUE ORDER BY price;

-- name: ListActiveProducts :many
SELECT p.* FROM products p JOIN games g ON g.id = p.game_id
WHERE p.active = TRUE AND g.active = TRUE
ORDER BY p.game_id, p.price, p.id;

-- name: ListProductsAdmin :many
SELECT * FROM products
WHERE (sqlc.narg('game_id')::bigint IS NULL OR game_id = sqlc.narg('game_id')::bigint)
ORDER BY game_id, price, id;

-- name: ListProductsByIDs :many
SELECT * FROM products WHERE id = ANY(sqlc.arg('ids')::bigint[]);

-- name: UpdateProductPrice :one
UPDATE products SET price = $2 WHERE id = $1 RETURNING *;

-- name: UpdateProductDetails :one
UPDATE products SET label = $2, category = $3, price = $4, old_price = $5
WHERE id = $1 RETURNING *;

-- name: DeactivateProduct :one
UPDATE products SET active = FALSE WHERE id = $1 RETURNING *;

-- name: ActivateProduct :one
UPDATE products SET active = TRUE WHERE id = $1 RETURNING *;