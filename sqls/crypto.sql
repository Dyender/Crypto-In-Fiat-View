create table if not exists assets(
    uuid uuid primary key default gen_random_uuid(),
    wallet_name TEXT NOT NULL DEFAULT 'manual',
    ticker varchar(4) not null,
    amount numeric(19, 8) not null default 0 check (amount >= 0),
    constraint assets_wallet_name_ticker_key unique (wallet_name, ticker)
)