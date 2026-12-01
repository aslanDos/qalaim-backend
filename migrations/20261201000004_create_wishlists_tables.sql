-- +goose Up
CREATE TABLE wishlists (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_shared BOOLEAN NOT NULL DEFAULT FALSE,
    share_token TEXT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_wishlists_user_id ON wishlists (user_id);
CREATE UNIQUE INDEX idx_wishlists_user_title ON wishlists (user_id, LOWER(title));

CREATE TABLE wishlist_items (
    id UUID PRIMARY KEY,
    wishlist_id UUID NOT NULL REFERENCES wishlists (id) ON DELETE CASCADE,
    catalog_item_id UUID NOT NULL REFERENCES catalog_items (id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'wanted' CHECK (status IN ('wanted', 'purchased')),
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (wishlist_id, catalog_item_id)
);

CREATE INDEX idx_wishlist_items_wishlist_id ON wishlist_items (wishlist_id, created_at DESC, id DESC);
CREATE INDEX idx_wishlist_items_catalog_item_id ON wishlist_items (catalog_item_id);

-- +goose Down
DROP TABLE IF EXISTS wishlist_items;
DROP TABLE IF EXISTS wishlists;
