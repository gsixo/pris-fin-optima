-- +goose Up
CREATE TABLE IF NOT EXISTS categories (
    id        BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name      VARCHAR(100) NOT NULL,
    icon      VARCHAR(50),
    color     VARCHAR(7),
    is_system TINYINT(1)   NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO categories (name, icon, color, is_system) VALUES
    ('Food & Groceries', 'shopping-cart',  '#4CAF50', 1),
    ('Transport',        'car',            '#2196F3', 1),
    ('Entertainment',    'film',           '#9C27B0', 1),
    ('Health',           'heart',          '#F44336', 1),
    ('Utilities',        'zap',            '#FF9800', 1),
    ('Shopping',         'bag',            '#00BCD4', 1),
    ('Income',           'trending-up',    '#8BC34A', 1),
    ('Other',            'more-horizontal','#9E9E9E', 1);

-- +goose Down
DROP TABLE IF EXISTS categories;
