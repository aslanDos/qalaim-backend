-- name: CreateCategory :one
INSERT INTO catalog_categories (id, user_id, name, description, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, user_id, name, description, created_at, updated_at;

-- name: GetCategoryByID :one
SELECT id, user_id, name, description, created_at, updated_at
FROM catalog_categories
WHERE id = $1 AND user_id = $2;

-- name: ListCategories :many
SELECT id, user_id, name, description, created_at, updated_at
FROM catalog_categories
WHERE user_id = $1
ORDER BY LOWER(name) ASC, id ASC;

-- name: UpdateCategory :one
UPDATE catalog_categories
SET name = $3,
    description = $4,
    updated_at = $5
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, name, description, created_at, updated_at;

-- name: DeleteCategory :execrows
DELETE FROM catalog_categories
WHERE id = $1 AND user_id = $2;

-- name: CreateItem :one
INSERT INTO catalog_items (
    id, user_id, category_id, title, url, price_minor, currency, store, image_url, notes, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, user_id, category_id, title, url, price_minor, currency, store, image_url, notes, created_at, updated_at;

-- name: GetItemByID :one
SELECT id, user_id, category_id, title, url, price_minor, currency, store, image_url, notes, created_at, updated_at
FROM catalog_items
WHERE id = $1 AND user_id = $2;

-- name: GetItemsByIDs :many
SELECT id, user_id, category_id, title, url, price_minor, currency, store, image_url, notes, created_at, updated_at
FROM catalog_items
WHERE user_id = $1 AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListItems :many
SELECT id, user_id, category_id, title, url, price_minor, currency, store, image_url, notes, created_at, updated_at
FROM catalog_items
WHERE user_id = $1
  AND (sqlc.narg('category_id')::uuid IS NULL OR category_id = sqlc.narg('category_id'))
  AND (sqlc.narg('uncategorized')::boolean IS NULL OR (sqlc.narg('uncategorized')::boolean = true AND category_id IS NULL))
  AND (sqlc.narg('store')::text IS NULL OR LOWER(store) = LOWER(sqlc.narg('store')))
  AND (
      sqlc.narg('q')::text IS NULL
      OR title ILIKE '%' || sqlc.narg('q') || '%'
      OR store ILIKE '%' || sqlc.narg('q') || '%'
      OR notes ILIKE '%' || sqlc.narg('q') || '%'
  )
ORDER BY created_at DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: CountItems :one
SELECT COUNT(*)
FROM catalog_items
WHERE user_id = $1
  AND (sqlc.narg('category_id')::uuid IS NULL OR category_id = sqlc.narg('category_id'))
  AND (sqlc.narg('uncategorized')::boolean IS NULL OR (sqlc.narg('uncategorized')::boolean = true AND category_id IS NULL))
  AND (sqlc.narg('store')::text IS NULL OR LOWER(store) = LOWER(sqlc.narg('store')))
  AND (
      sqlc.narg('q')::text IS NULL
      OR title ILIKE '%' || sqlc.narg('q') || '%'
      OR store ILIKE '%' || sqlc.narg('q') || '%'
      OR notes ILIKE '%' || sqlc.narg('q') || '%'
  );

-- name: UpdateItem :one
UPDATE catalog_items
SET category_id = $3,
    title = $4,
    url = $5,
    price_minor = $6,
    currency = $7,
    store = $8,
    image_url = $9,
    notes = $10,
    updated_at = $11
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, category_id, title, url, price_minor, currency, store, image_url, notes, created_at, updated_at;

-- name: DeleteItem :execrows
DELETE FROM catalog_items
WHERE id = $1 AND user_id = $2;
