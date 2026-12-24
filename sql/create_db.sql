CREATE TABLE `url_map` (
                           `id`           BIGINT       NOT NULL AUTO_INCREMENT,
                           `short_key`    VARCHAR(45)  NOT NULL DEFAULT '',
                           `original_url` VARCHAR(512) NOT NULL DEFAULT '',
                           `times`        BIGINT       NOT NULL DEFAULT 0,
                           `create_at`    BIGINT       NOT NULL DEFAULT 0,
                           `update_at`    BIGINT       NOT NULL DEFAULT 0,
                           PRIMARY KEY (`id`),
                           UNIQUE KEY `uk_short_key` (`short_key`),
                           KEY `idx_original_url` (`original_url`(191))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='全局短链映射';

CREATE TABLE `url_map_user` (
                                `id`           BIGINT       NOT NULL AUTO_INCREMENT,
                                `user_id`      BIGINT       NOT NULL DEFAULT 0,
                                `short_key`    VARCHAR(45)  NOT NULL DEFAULT '',
                                `original_url` VARCHAR(512) NOT NULL DEFAULT '',
                                `times`        BIGINT       NOT NULL DEFAULT 0,
                                `create_at`    BIGINT       NOT NULL DEFAULT 0,
                                `update_at`    BIGINT       NOT NULL DEFAULT 0,
                                PRIMARY KEY (`id`),
                                UNIQUE KEY `uk_user_short` (`user_id`, `short_key`),
                                KEY `idx_short_key` (`short_key`),
                                KEY `idx_original_url` (`original_url`(191))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户维度短链映射';
