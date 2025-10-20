-- +goose Up
-- +goose StatementBegin
CREATE TYPE information_center_resource_type AS ENUM(
    'PDF',
    'TEXT',
    'SLIDES',
    'VIDEO',
    'CHECKLIST',
    'TEMPLATE'
    );

CREATE TABLE information_center_categories
(
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    icon VARCHAR(50) NOT NULL,
    name VARCHAR(200) NOT NULL,
    created_at      timestamptz      DEFAULT now() NOT NULL,
    updated_at      timestamptz      DEFAULT now() NOT NULL
);

CREATE TABLE information_center_resources
(
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id     UUID NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    type information_center_resource_type NOT NULL,
    filename VARCHAR(200),
    created_at      timestamptz      DEFAULT now() NOT NULL,
    updated_at      timestamptz      DEFAULT now() NOT NULL,
    CONSTRAINT fk_information_center_resources_category
        FOREIGN KEY (category_id)
            REFERENCES information_center_categories(id)
            ON DELETE CASCADE
);

-- Create indexes for better performance
CREATE INDEX idx_information_center_resources_category_id
    ON information_center_resources(category_id);

CREATE INDEX idx_information_center_resources_type
    ON information_center_resources(type);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE information_center_resources;
DROP TABLE information_center_categories;
DROP TYPE information_center_resource_type;
-- +goose StatementEnd