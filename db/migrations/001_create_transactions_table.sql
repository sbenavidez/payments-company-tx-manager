-- Migration: Create transactions table
-- Description: Schema for transaction manager service - logs all transactions and their lifecycle

CREATE TABLE IF NOT EXISTS transactions (
    id VARCHAR(36) PRIMARY KEY,
    merchant_id VARCHAR(50) NOT NULL,
    merchant_name VARCHAR(100),
    merchant_category_code VARCHAR(10),
    original_amount DECIMAL(15,4) NOT NULL,
    original_currency VARCHAR(3) NOT NULL,
    converted_amount DECIMAL(15,4),
    converted_currency VARCHAR(3) DEFAULT 'USD',
    exchange_rate DECIMAL(15,8),
    card_number VARCHAR(19) NOT NULL,
    card_number_masked VARCHAR(19),
    card_expiry VARCHAR(7) NOT NULL,
    card_holder_name VARCHAR(100),
    status VARCHAR(30) NOT NULL DEFAULT 'PENDING',
    conversion_id VARCHAR(36),
    authorization_id VARCHAR(36),
    authorization_code VARCHAR(10),
    response_code VARCHAR(5),
    response_message VARCHAR(255),
    error_message VARCHAR(500),
    request_timestamp TIMESTAMP NOT NULL,
    completed_timestamp TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    INDEX idx_merchant_id (merchant_id),
    INDEX idx_status (status),
    INDEX idx_request_timestamp (request_timestamp),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Transaction status log table to track the complete lifecycle
CREATE TABLE IF NOT EXISTS transaction_status_logs (
    id VARCHAR(36) PRIMARY KEY,
    transaction_id VARCHAR(36) NOT NULL,
    previous_status VARCHAR(30),
    new_status VARCHAR(30) NOT NULL,
    message VARCHAR(500),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_transaction_id (transaction_id),
    INDEX idx_created_at (created_at),
    CONSTRAINT fk_transaction_status_log_transaction FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Add comments for table documentation
ALTER TABLE transactions COMMENT = 'Stores payment transaction requests, orchestration state, and results';
ALTER TABLE transaction_status_logs COMMENT = 'Tracks the complete lifecycle and state changes of each transaction';
