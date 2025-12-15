-- Foodiary base schema

-- Users for authentication
CREATE TABLE users (
    id INTEGER NOT NULL PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    hashed_password CHAR(60) NOT NULL,
    created DATETIME NOT NULL
);

ALTER TABLE users ADD CONSTRAINT users_uc_email UNIQUE (email);

------------------------------------------------------------------

-- Restaurants table replaces snippets
CREATE TABLE restaurants (
    id INTEGER NOT NULL PRIMARY KEY AUTO_INCREMENT,
    user_id INTEGER NOT NULL,
    name VARCHAR(100) NOT NULL,
    location VARCHAR(100) NOT NULL DEFAULT '',
    notes TEXT,
    rating INTEGER NOT NULL DEFAULT 0,
    created DATETIME NOT NULL,
    CONSTRAINT restaurants_fk_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Index on created for latest queries
CREATE INDEX idx_restaurants_created ON restaurants(created);
CREATE INDEX idx_restaurants_user_id ON restaurants(user_id);

------------------------------------------------------------------

-- Sessions used by SCS
CREATE TABLE sessions (
    token CHAR(43) PRIMARY KEY,
    data BLOB NOT NULL,
    expiry TIMESTAMP(6) NOT NULL
);

CREATE INDEX sessions_expiry_idx ON sessions (expiry);

------------------------------------------------------------------

-- Optional: tagging foundation (many-to-many)
CREATE TABLE tags (
    id INTEGER NOT NULL PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(64) NOT NULL
);

ALTER TABLE tags ADD CONSTRAINT tags_uc_name UNIQUE (name);

CREATE TABLE restaurant_tags (
    restaurant_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (restaurant_id, tag_id),
    CONSTRAINT restaurant_tags_fk_restaurant FOREIGN KEY (restaurant_id) REFERENCES restaurants(id) ON DELETE CASCADE,
    CONSTRAINT restaurant_tags_fk_tag FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
);

------------------------------------------------------------------

