CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

INSERT INTO users (email, password_hash) 
VALUES ('admin@mail.com', '$2a$10$Dy9pUlzb0vhEk6BQgeDaXe0gyVWZ5lWPT4cU/LZcjai4uqdzRDhey') 
ON CONFLICT (email) DO NOTHING;