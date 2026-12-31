-- +goose Up
-- +goose StatementBegin
ALTER TABLE media_items ADD COLUMN author TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE media_items DROP COLUMN author;
-- +goose StatementEnd
