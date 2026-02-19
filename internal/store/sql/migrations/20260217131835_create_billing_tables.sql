-- +goose Up
-- +goose StatementBegin
CREATE TABLE tax_heads
(
    id          UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name        VARCHAR(255)                           NOT NULL,
    code        VARCHAR(10)                            NOT NULL,
    description TEXT                                   NOT NULL,
    status      VARCHAR(16)                            NOT NULL DEFAULT 'ACTIVE',
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT tax_heads_code_unique UNIQUE (code)
);

CREATE TABLE application_tax_heads
(
    id               UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    tax_head_id      UUID                                   NOT NULL references tax_heads (id) ON DELETE CASCADE,
    application_type application_type                       NOT NULL,
    created_at       TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at       TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT application_tax_heads_app_type_unique UNIQUE (application_type)
);

CREATE TABLE service_costs
(
    id           UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name         VARCHAR(255)                           NOT NULL,
    is_surcharge BOOLEAN                                NOT NULL DEFAULT FALSE,
    code         VARCHAR(10)                            NOT NULL,
    currency     VARCHAR(50)                            NOT NULL,
    amount       NUMERIC                                NOT NULL,
    created_at   TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at   TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT service_costs_code_unique UNIQUE (code)
);

CREATE TABLE billable_services
(
    id               UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    application_type application_type                       NOT NULL,
    service_cost_id  UUID                                   NOT NULL references service_costs (id) ON DELETE CASCADE,
    created_at       TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at       TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT billable_services_app_type_service_unique
        UNIQUE (application_type, service_cost_id)
);


CREATE TABLE bills
(
    id             UUID PRIMARY KEY          DEFAULT gen_random_uuid(),
    application_id UUID             NOT NULL UNIQUE REFERENCES applications (id) ON DELETE CASCADE,
    currency       VARCHAR(50)      NOT NULL,
    rate           DOUBLE PRECISION NOT NULL DEFAULT 1,
    tax_head_id    UUID             NOT NULL REFERENCES tax_heads,
    grand_total    NUMERIC          NOT NULL DEFAULT 0,
    created_at     TIMESTAMP WITH TIME ZONE  DEFAULT NOW() NOT NULL,
    updated_at     TIMESTAMP WITH TIME ZONE  DEFAULT NOW() NOT NULL
);

CREATE TABLE bill_items
(
    id         UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    bill_id    UUID         NOT NULL references bills ON DELETE CASCADE,
    name       VARCHAR(255) NOT NULL,
    code       VARCHAR(255) NOT NULL,
    quantity   BIGINT       NOT NULL    DEFAULT 1,
    unit_cost  NUMERIC      NOT NULL    DEFAULT 0,
    total      NUMERIC GENERATED ALWAYS AS (quantity * unit_cost) STORED,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE tax_heads;
DROP TABLE application_tax_heads;
DROP TABLE service_costs;
DROP TABLE billable_services;
DROP TABLE bill_items;
DROP TABLE bills;
-- +goose StatementEnd
