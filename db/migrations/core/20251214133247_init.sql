-- Create "restaurants" table
CREATE TABLE `restaurants` (
    `id` int NOT NULL AUTO_INCREMENT,
    `name` varchar(100) NOT NULL,
    `location` varchar(100) NOT NULL DEFAULT "",
    `notes` text NULL,
    `rating` int NOT NULL DEFAULT 0,
    `created` datetime NOT NULL,
    PRIMARY KEY (`id`),
    INDEX `idx_restaurants_created` (`created`)
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
-- Create "sessions" table
CREATE TABLE `sessions` (
    `token` char(43) NOT NULL,
    `data` blob NOT NULL,
    `expiry` timestamp(6) NOT NULL,
    PRIMARY KEY (`token`),
    INDEX `sessions_expiry_idx` (`expiry`)
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
-- Create "users" table
CREATE TABLE `users` (
    `id` int NOT NULL AUTO_INCREMENT,
    `name` varchar(255) NOT NULL,
    `email` varchar(255) NOT NULL,
    `hashed_password` char(60) NOT NULL,
    `created` datetime NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE INDEX `users_uc_email` (`email`)
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
-- Create "tags" table
CREATE TABLE `tags` (
    `id` int NOT NULL AUTO_INCREMENT,
    `name` varchar(64) NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE INDEX `tags_uc_name` (`name`)
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
-- Create "restaurant_tags" table
CREATE TABLE `restaurant_tags` (
    `restaurant_id` int NOT NULL,
    `tag_id` int NOT NULL,
    PRIMARY KEY (`restaurant_id`, `tag_id`),
    INDEX `restaurant_tags_fk_tag` (`tag_id`),
    CONSTRAINT `restaurant_tags_fk_restaurant` FOREIGN KEY (`restaurant_id`) REFERENCES `restaurants` (`id`) ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT `restaurant_tags_fk_tag` FOREIGN KEY (`tag_id`) REFERENCES `tags` (`id`) ON UPDATE NO ACTION ON DELETE CASCADE
) CHARSET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
