-- +goose Up
CREATE TABLE IF NOT EXISTS offers (
    id                BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    person_id         BIGINT UNSIGNED NOT NULL,
    category_id       BIGINT UNSIGNED NULL,
    title             VARCHAR(255)    NOT NULL,
    description       TEXT            NOT NULL,
    potential_savings DECIMAL(15,2)   NULL,
    status            ENUM('active','dismissed','applied') NOT NULL DEFAULT 'active',
    period_start      DATE            NOT NULL,
    period_end        DATE            NOT NULL,
    generated_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (person_id)   REFERENCES persons(id)    ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE SET NULL,
    INDEX idx_offers_person (person_id),
    INDEX idx_offers_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE IF EXISTS offers;
