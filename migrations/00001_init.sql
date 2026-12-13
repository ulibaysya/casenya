-- +goose Up
CREATE TABLE IF NOT EXISTS items (
    id bigserial PRIMARY KEY,
    name text NOT NULL UNIQUE,
    image_url text
);

CREATE TABLE IF NOT EXISTS item_tag_keys (
    id bigserial PRIMARY KEY,
    name text NOT NULL UNIQUE,
    is_public bool NOT NULL DEFAULT FALSE
);
CREATE TABLE IF NOT EXISTS item_tag_values (
    id bigserial PRIMARY KEY,
    item_tag_key_id bigint NOT NULL REFERENCES item_tag_keys (id),
    name text NOT NULL,
    UNIQUE (item_tag_key_id, name)
);

CREATE TABLE IF NOT EXISTS item_tag_relations (
    item_id bigint NOT NULL REFERENCES items (id),
    item_tag_value_id bigint NOT NULL REFERENCES item_tag_values (id),
    PRIMARY KEY (item_id, item_tag_value_id)
);

-- +goose Down
DROP TABLE item_tag_relations;
DROP TABLE item_tag_values;
DROP TABLE item_tag_keys;

DROP TABLE items;
