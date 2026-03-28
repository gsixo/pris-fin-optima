-- +goose Up
CREATE TABLE IF NOT EXISTS transactions (
    id               BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    account_id       BIGINT UNSIGNED NOT NULL,
    category_id      BIGINT UNSIGNED NOT NULL,
    store            VARCHAR(255)    NOT NULL,
    amount           DECIMAL(15,2)   NOT NULL,
    type             ENUM('income','expense') NOT NULL DEFAULT 'expense',
    transaction_date DATE            NOT NULL,
    description      TEXT,
    created_at       DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (account_id)  REFERENCES accounts(id)   ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE RESTRICT,
    INDEX idx_tx_account   (account_id),
    INDEX idx_tx_category  (category_id),
    INDEX idx_tx_date      (transaction_date),
    INDEX idx_tx_acct_date (account_id, transaction_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE IF EXISTS transactions;
