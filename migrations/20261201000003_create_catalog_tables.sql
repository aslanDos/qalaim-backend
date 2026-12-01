-- +goose Up
CREATE TABLE catalog_categories (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_catalog_categories_user_id ON catalog_categories (user_id);
CREATE UNIQUE INDEX idx_catalog_categories_user_name ON catalog_categories (user_id, LOWER(name));

CREATE TABLE catalog_items (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    category_id UUID REFERENCES catalog_categories (id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    url TEXT NOT NULL DEFAULT '',
    price_minor BIGINT,
    currency TEXT,
    store TEXT NOT NULL DEFAULT '',
    image_url TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_catalog_items_user_id ON catalog_items (user_id);
CREATE INDEX idx_catalog_items_user_category ON catalog_items (user_id, category_id);
CREATE INDEX idx_catalog_items_user_created ON catalog_items (user_id, created_at DESC, id DESC);

-- +goose Down
DROP TABLE IF EXISTS catalog_items;
DROP TABLE IF EXISTS catalog_categories;
