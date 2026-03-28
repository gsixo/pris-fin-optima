-- +goose Up
CREATE TABLE IF NOT EXISTS accounts (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    person_id  BIGINT UNSIGNED NOT NULL,
    name       VARCHAR(255)    NOT NULL,
    type       ENUM('checking','savings','credit','cash') NOT NULL DEFAULT 'checking',
    currency   CHAR(3)         NOT NULL DEFAULT 'RUB',
    balance    DECIMAL(15,2)   NOT NULL DEFAULT 0.00,
    created_at DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (person_id) REFERENCES persons(id) ON DELETE CASCADE,
    INDEX idx_accounts_person (person_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE IF EXISTS accounts;
