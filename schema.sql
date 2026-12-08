-- lab4 数据库建表语句（user / video / favorite / follows）
-- 与 biz/dal/db 下的 GORM 模型保持一致：
--   NamingStrategy.SingularTable = true  -> 表名为单数
--   DisableForeignKeyConstraintWhenMigrating = true -> 不生成物理外键约束
-- 字段类型按 gorm mysql driver 的映射规则书写，避免 AutoMigrate 反复 ALTER：
--   uint -> bigint unsigned，无索引的 string -> longtext，带索引的 string -> varchar(191)

CREATE DATABASE IF NOT EXISTS `lab4v2` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
USE `lab4v2`;

-- ---------------------------------------------------------------
-- user
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `user` (
  `id`         bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3)     DEFAULT NULL,
  `updated_at` datetime(3)     DEFAULT NULL,
  `deleted_at` datetime(3)     DEFAULT NULL,
  `username`   varchar(191)    DEFAULT NULL,
  `password`   longtext,
  `avatar_url` longtext,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_user_username` (`username`),
  KEY `idx_user_deleted_at` (`deleted_at`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

-- ---------------------------------------------------------------
-- video
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `video` (
  `id`            varchar(64)     NOT NULL,
  `created_at`    datetime(3)     DEFAULT NULL,
  `updated_at`    datetime(3)     DEFAULT NULL,
  `deleted_at`    datetime(3)     DEFAULT NULL,
  `uid`           bigint unsigned NOT NULL,
  `video_url`     longtext,
  `cover_url`     longtext,
  `title`         longtext,
  `description`   longtext,
  `visit_count`   bigint unsigned DEFAULT NULL,
  `like_count`    bigint unsigned DEFAULT NULL,
  `comment_count` bigint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_video_deleted_at` (`deleted_at`),
  KEY `idx_visit_count` (`visit_count`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

-- ---------------------------------------------------------------
-- favorite
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `favorite` (
  `id`         bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime(3)     DEFAULT NULL,
  `updated_at` datetime(3)     DEFAULT NULL,
  `deleted_at` datetime(3)     DEFAULT NULL,
  `uid`        bigint unsigned DEFAULT NULL,
  `action`     varchar(191)    DEFAULT NULL,
  `vid`        varchar(191)    DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_favorite_deleted_at` (`deleted_at`),
  KEY `idx_uid_action` (`uid`, `action`, `vid`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

-- ---------------------------------------------------------------
-- follows（结构体名 Follows，SingularTable 下即为 follows）
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS `follows` (
  `id`          bigint unsigned NOT NULL AUTO_INCREMENT,
  `created_at`  datetime(3)     DEFAULT NULL,
  `updated_at`  datetime(3)     DEFAULT NULL,
  `deleted_at`  datetime(3)     DEFAULT NULL,
  `user_id`     bigint unsigned DEFAULT NULL,
  `follower_id` bigint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_follows_deleted_at` (`deleted_at`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;
