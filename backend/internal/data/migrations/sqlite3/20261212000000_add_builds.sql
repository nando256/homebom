-- +goose Up
CREATE TABLE IF NOT EXISTS builds
(
    id             uuid                     not null
        primary key,
    created_at     datetime                 not null,
    updated_at     datetime                 not null,
    name           text                     not null,
    description    text,
    status         text    default 'draft'  not null,
    stock_consumed bool    default false    not null,
    consumed_at    datetime,
    group_id       uuid                     not null
        constraint builds_groups_builds
            references groups
            on delete cascade
);

CREATE INDEX IF NOT EXISTS build_name ON builds(name);
CREATE INDEX IF NOT EXISTS build_status ON builds(status);
CREATE INDEX IF NOT EXISTS build_group_id ON builds(group_id);

CREATE TABLE IF NOT EXISTS build_items
(
    id         uuid             not null
        primary key,
    created_at datetime         not null,
    updated_at datetime         not null,
    build_id   uuid             not null
        constraint build_items_builds_build_items
            references builds
            on delete cascade,
    entity_id  uuid             not null
        constraint build_items_entities_build_items
            references entities
            on delete cascade,
    quantity   integer          not null,
    notes      text
);

CREATE UNIQUE INDEX IF NOT EXISTS builditem_build_id_entity_id ON build_items(build_id, entity_id);
CREATE INDEX IF NOT EXISTS builditem_entity_id ON build_items(entity_id);

-- +goose Down
DROP INDEX IF EXISTS builditem_entity_id;
DROP INDEX IF EXISTS builditem_build_id_entity_id;
DROP TABLE IF EXISTS build_items;

DROP INDEX IF EXISTS build_group_id;
DROP INDEX IF EXISTS build_status;
DROP INDEX IF EXISTS build_name;
DROP TABLE IF EXISTS builds;
