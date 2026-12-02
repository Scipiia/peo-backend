-- Изменение структуры таблицы dem_products_instances_al --

ALTER TABLE `dem_product_instances_al` ADD COLUMN `params` varchar(255) DEFAULT NULL AFTER `sqr_stv`,
MODIFY COLUMN `customer` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci DEFAULT NULL;