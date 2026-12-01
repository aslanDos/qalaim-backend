-- +goose Up
ALTER TABLE wishlists
    ADD COLUMN hide_reserved_from_owner BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE wishlist_items
    DROP CONSTRAINT IF EXISTS wishlist_items_status_check;

ALTER TABLE wishlist_items
    ADD CONSTRAINT wishlist_items_status_check
    CHECK (status IN ('wanted', 'reserved', 'purchased'));

ALTER TABLE wishlist_items
    ADD COLUMN reserved_by_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN reservation_token_hash TEXT,
    ADD COLUMN reserved_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE wishlist_items
    DROP COLUMN IF EXISTS reserved_at,
    DROP COLUMN IF EXISTS reservation_token_hash,
    DROP COLUMN IF EXISTS reserved_by_name;

ALTER TABLE wishlist_items
    DROP CONSTRAINT IF EXISTS wishlist_items_status_check;

UPDATE wishlist_items
SET status = 'wanted'
WHERE status = 'reserved';

ALTER TABLE wishlist_items
    ADD CONSTRAINT wishlist_items_status_check
    CHECK (status IN ('wanted', 'purchased'));

ALTER TABLE wishlists
    DROP COLUMN IF EXISTS hide_reserved_from_owner;
