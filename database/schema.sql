-- Shared customers table (MySQL 8+/9, utf8mb4).
-- Apps also keep their own framework migrations (users/cache/jobs/sessions).
-- Prefer running each app's migrations; this file is the contract reference.

CREATE TABLE IF NOT EXISTS customers (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NULL,
    company VARCHAR(255) NULL,
    city VARCHAR(100) NULL,
    country VARCHAR(100) NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    notes TEXT NULL,
    created_at TIMESTAMP(6) NULL,
    updated_at TIMESTAMP(6) NULL,
    UNIQUE KEY customers_email_unique (email),
    KEY customers_status_index (status),
    KEY customers_name_index (name),
    KEY customers_city_country_index (city, country)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
