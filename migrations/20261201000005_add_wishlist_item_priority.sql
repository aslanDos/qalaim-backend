-- +goose Up
ALTER TABLE wishlist_items
    ADD COLUMN priority TEXT NOT NULL DEFAULT 'normal'
    CHECK (priority IN ('low', 'normal', 'high'));

-- +goose Down
ALTER TABLE wishlist_items
    DROP COLUMN IF EXISTS priority;
