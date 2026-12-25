CREATE SCHEMA IF NOT EXISTS `mediahub` DEFAULT CHARACTER SET utf8mb4;
USE `mediahub`;

CREATE TABLE IF NOT EXISTS `mediahub`.`url_map` (
    `id`           BIGINT       NOT NULL AUTO_INCREMENT,
    `short_key`    VARCHAR(45)  NULL DEFAULT NULL,
    `original_url` VARCHAR(512) NULL DEFAULT NULL,
    `times`        BIGINT       NOT NULL DEFAULT 0,
    `create_at`    BIGINT       NOT NULL DEFAULT 0,
    `update_at`    BIGINT       NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`),
    UNIQUE KEY `index_short_key` (`short_key`),
    UNIQUE KEY `index_original_url` (`original_url`)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COMMENT = '公开短链映射';

CREATE TABLE IF NOT EXISTS `mediahub`.`url_map_user` (
    `id`           BIGINT       NOT NULL AUTO_INCREMENT,
    `user_id`      BIGINT       NOT NULL,
    `short_key`    VARCHAR(45)  NULL DEFAULT NULL,
    `original_url` VARCHAR(512) NULL DEFAULT NULL,
    `times`        BIGINT       NOT NULL DEFAULT 0,
    `create_at`    BIGINT       NOT NULL DEFAULT 0,
    `update_at`    BIGINT       NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`),
    UNIQUE KEY `index_user_short_key` (`user_id`, `short_key`),
    KEY `index_short_key` (`short_key`),
    UNIQUE KEY `index_user_original_url` (`user_id`, `original_url`)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COMMENT = '用户短链映射';
