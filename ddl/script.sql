CREATE TABLE users
(
    id            SERIAL PRIMARY KEY,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    created_at    TIMESTAMP DEFAULT NOW()
);


CREATE TABLE documents
(
    id           SERIAL PRIMARY KEY,
    owner_id     INTEGER      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title        VARCHAR(255) NOT NULL,
    body         TEXT         NOT NULL,
    filename     VARCHAR(255),
    storage_name VARCHAR(255),
    mime_type    VARCHAR(100),
    is_public    BOOLEAN   DEFAULT FALSE,
    created_at   TIMESTAMP DEFAULT NOW(),
    updated_at   TIMESTAMP DEFAULT NOW()
);


CREATE OR REPLACE FUNCTION update_timestamp()
    RETURNS TRIGGER AS
$$
BEGIN
    NEW.updated_at = NOW();
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_documents_timestamp
    BEFORE UPDATE
    ON documents
    FOR EACH ROW
    EXECUTE PROCEDURE update_timestamp();


CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO users (email, password_hash)
VALUES ('admin@admin.com',
        crypt('123456', gen_salt('bf')));
