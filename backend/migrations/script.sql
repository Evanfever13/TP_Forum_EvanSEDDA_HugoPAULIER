-- -------------------------
-- TABLE: Roles
-- -------------------------
CREATE TABLE IF NOT EXISTS roles (
    id_roles INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

-- -------------------------
-- TABLE: Users
-- -------------------------
CREATE TABLE IF NOT EXISTS users (
    id_users INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    date_creation TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    id_roles INT,
    FOREIGN KEY (id_roles) REFERENCES roles(id_roles)
);

-- -------------------------
-- TABLE: Threads
-- -------------------------
CREATE TABLE IF NOT EXISTS threads (
    id_threads INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(100) NOT NULL,
    id_users INT,
    FOREIGN KEY (id_users) REFERENCES users(id_users)
);

-- -------------------------
-- TABLE: Posts
-- -------------------------
CREATE TABLE IF NOT EXISTS posts (
    id_posts INT AUTO_INCREMENT PRIMARY KEY,
    posts TEXT NOT NULL,
    id_users INT,
    id_threads INT,
    FOREIGN KEY (id_users) REFERENCES users(id_users),
    FOREIGN KEY (id_threads) REFERENCES threads(id_threads)
);

-- -------------------------
-- TABLE: Votes
-- -------------------------
CREATE TABLE IF NOT EXISTS votes (
    id_votes INT AUTO_INCREMENT PRIMARY KEY,
    id_users INT,
    id_posts INT,
    vote INT,
    FOREIGN KEY (id_users) REFERENCES users(id_users),
    FOREIGN KEY (id_posts) REFERENCES posts(id_posts)
);
