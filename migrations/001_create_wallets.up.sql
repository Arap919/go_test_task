CREATE TABLE wallets (
    wallet_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    balance BIGINT NOT NULL CHECK (balance >= 0)
);

INSERT INTO wallets (wallet_id, balance)
VALUES
    ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 100000),
    ('b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 25050)
ON CONFLICT (wallet_id) DO NOTHING;