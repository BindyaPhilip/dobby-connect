-- +goose Up
-- +goose StatementBegin
CREATE TABLE tracking_numbers (
                                      id UUID DEFAULT gen_random_uuid() NOT NULL,
                                      seq_prefix varchar(10) NOT NULL,
                                      seq_infix varchar(10) NOT NULL,
                                      seq_usage varchar(50) NOT NULL,
                                      seq_number int4 NOT NULL,
                                      generated_number varchar(32) NOT NULL,
                                      created_at timestamptz DEFAULT now() NOT NULL,
                                      updated_at timestamptz DEFAULT now() NOT NULL,
                                      CONSTRAINT tracking_numbers_pkey PRIMARY KEY (id)
);
CREATE INDEX idx_tracking_numbers_prefix_infix_sequence_number ON tracking_numbers USING btree (seq_prefix, seq_infix, seq_number);
CREATE UNIQUE INDEX uk_gen_tracking_number ON tracking_numbers USING btree (generated_number);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
    DROP TABLE IF EXISTS tracking_numbers;
-- +goose StatementEnd
