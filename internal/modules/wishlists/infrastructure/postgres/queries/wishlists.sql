-- name: CreateWishlist :one
INSERT INTO wishlists (id, user_id, title, description, is_shared, share_token, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, user_id, title, description, is_shared, share_token, created_at, updated_at;

-- name: GetWishlistByID :one
SELECT id, user_id, title, description, is_shared, share_token, created_at, updated_at
FROM wishlists
WHERE id = $1 AND user_id = $2;

-- name: GetSharedWishlistByToken :one
SELECT id, user_id, title, description, is_shared, share_token, created_at, updated_at
FROM wishlists
WHERE share_token = $1 AND is_shared = TRUE;

-- name: ListWishlistsByUser :many
SELECT
    w.id,
    w.user_id,
    w.title,
    w.description,
    w.is_shared,
    w.share_token,
    w.created_at,
    w.updated_at,
    COUNT(wi.id)::BIGINT AS item_count
FROM wishlists w
LEFT JOIN wishlist_items wi ON wi.wishlist_id = w.id
WHERE w.user_id = $1
GROUP BY w.id
ORDER BY w.created_at DESC, w.id DESC;

-- name: UpdateWishlist :one
UPDATE wishlists
SET title = $3,
    description = $4,
    is_shared = $5,
    share_token = $6,
    updated_at = $7
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, title, description, is_shared, share_token, created_at, updated_at;

-- name: DeleteWishlist :execrows
DELETE FROM wishlists
WHERE id = $1 AND user_id = $2;

-- name: AddWishlistItem :one
INSERT INTO wishlist_items (id, wishlist_id, catalog_item_id, status, note, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, wishlist_id, catalog_item_id, status, note, created_at, updated_at;

-- name: GetWishlistItemByID :one
SELECT wi.id, wi.wishlist_id, wi.catalog_item_id, wi.status, wi.note, wi.created_at, wi.updated_at
FROM wishlist_items wi
JOIN wishlists w ON w.id = wi.wishlist_id
WHERE wi.id = $1 AND wi.wishlist_id = $2 AND w.user_id = $3;

-- name: ListWishlistItems :many
SELECT id, wishlist_id, catalog_item_id, status, note, created_at, updated_at
FROM wishlist_items
WHERE wishlist_id = $1
ORDER BY created_at DESC, id DESC;

-- name: UpdateWishlistItem :one
UPDATE wishlist_items
SET status = $3,
    note = $4,
    updated_at = $5
WHERE id = $1 AND wishlist_id = $2
RETURNING id, wishlist_id, catalog_item_id, status, note, created_at, updated_at;

-- name: DeleteWishlistItem :execrows
DELETE FROM wishlist_items wi
USING wishlists w
WHERE wi.id = $1 AND wi.wishlist_id = $2 AND wi.wishlist_id = w.id AND w.user_id = $3;
