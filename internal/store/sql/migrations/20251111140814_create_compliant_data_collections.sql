
-- +goose Up
-- +goose StatementBegin
CREATE TABLE complaint_data_collections (
     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

     complaint_id UUID NOT NULL REFERENCES complaints(id)
         ON DELETE CASCADE ON UPDATE CASCADE,

     data_collection_id UUID NOT NULL REFERENCES data_collections(id)
         ON DELETE RESTRICT ON UPDATE CASCADE,

     name VARCHAR(255) NOT NULL,
     options JSONB NOT NULL,

     created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
     updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

     UNIQUE (complaint_id, data_collection_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS complaint_data_collections;
-- +goose StatementEnd
