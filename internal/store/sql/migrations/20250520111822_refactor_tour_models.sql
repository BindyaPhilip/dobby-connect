-- +goose Up
-- +goose StatementBegin
alter table tour.bookings
    add contact_email varchar default 'tourist-contact@nfa.go.ug' not null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings
    drop column contact_email;    
-- +goose StatementEnd
