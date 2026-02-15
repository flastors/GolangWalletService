-- +goose Up
-- +goose StatementBegin
ALTER TABLE wallets ADD CONSTRAINT check_balance_positive CHECK (balance >= 0);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP CONSTRAINT IF EXISTS check_balance_positive ON wallets;
-- +goose StatementEnd
