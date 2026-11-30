create table if not exists assets(
    uuid uuid primary key default gen_random_uuid(),
    ticker varchar(4) not null unique 

)