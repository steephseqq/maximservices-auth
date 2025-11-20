CREATE TABLE IF NOT EXISTS users_auth(
    uuid TEXT NOT NULL PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    auth_key INTEGER,
    is_verificated BOOL NOT NULL
)
