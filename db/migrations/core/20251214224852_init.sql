-- Step 1: Add nullable user_id column
ALTER TABLE `restaurants` ADD COLUMN `user_id` int NULL AFTER `id`;

-- Step 2: Backfill all restaurants.user_id with a valid value (lowest user id)
UPDATE `restaurants` SET `user_id` = (SELECT MIN(`id`) FROM `users`) WHERE `user_id` IS NULL;

-- Step 3: Alter to NOT NULL, add index and FK
ALTER TABLE `restaurants`
  MODIFY COLUMN `user_id` int NOT NULL,
  ADD INDEX `idx_restaurants_user_id` (`user_id`),
  ADD CONSTRAINT `restaurants_fk_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON UPDATE NO ACTION ON DELETE CASCADE;
