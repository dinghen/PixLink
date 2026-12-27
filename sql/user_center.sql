CREATE SCHEMA IF NOT EXISTS `mediahub` DEFAULT CHARACTER SET utf8mb4;
USE `mediahub`;

CREATE TABLE IF NOT EXISTS `mediahub`.`user` (
    `id`         BIGINT       NOT NULL AUTO_INCREMENT,
    `username`   VARCHAR(255) DEFAULT NULL,
    `phone`      VARCHAR(255) DEFAULT NULL,
    `name`       VARCHAR(255) NOT NULL DEFAULT '',
    `avatar_url` VARCHAR(255) NOT NULL DEFAULT '',
    `email`      VARCHAR(255) DEFAULT NULL,
    `pwd`        VARCHAR(255) NOT NULL DEFAULT '',
    `state`      INT          NOT NULL DEFAULT 0,
    `create_at`  BIGINT       NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`),
    UNIQUE KEY `unique_username` (`username`),
    UNIQUE KEY `unique_email` (`email`),
    UNIQUE KEY `unique_phone` (`phone`)
) ENGINE = InnoDB DEFAULT CHARACTER SET = utf8mb4 COMMENT = '用户账号';
