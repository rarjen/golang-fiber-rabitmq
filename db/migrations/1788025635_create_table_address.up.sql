CREATE TABLE addresses
(
    id          VARCHAR(100) NOT NULL,
    contact_id  VARCHAR(100) NOT NULL,
    street      VARCHAR(255) NULL,
    city        VARCHAR(255) NULL,
    province    VARCHAR(255) NULL,
    postal_code VARCHAR(10)  NULL,
    country     VARCHAR(100) NULL,
    created_at  BIGINT       NOT NULL,
    updated_at  BIGINT       NOT NULL,
    PRIMARY KEY (id),
    CONSTRAINT fk_addresses_contact_id FOREIGN KEY (contact_id) REFERENCES contacts (id)
);