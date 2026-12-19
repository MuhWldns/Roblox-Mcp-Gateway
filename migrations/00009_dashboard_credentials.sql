-- +goose Up
CREATE TABLE dashboard_credentials (
 user_id CHAR(36) NOT NULL,
 password_hash VARBINARY(60) NOT NULL,
 PRIMARY KEY (user_id),
 CONSTRAINT fk_dashboard_credentials_user FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
-- +goose Down
DROP TABLE IF EXISTS dashboard_credentials;
