-- LifeTrack 数据库初始化脚本
-- 创建数据库
CREATE DATABASE IF NOT EXISTS lifetrack CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE lifetrack;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_email (email),
    INDEX idx_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 规划表
CREATE TABLE IF NOT EXISTS plans (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    due_date DATE,
    priority TINYINT DEFAULT 0 COMMENT '0:低 1:中 2:高',
    status TINYINT DEFAULT 0 COMMENT '0:待办 1:进行中 2:已完成',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_status (status),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 打卡项目表
CREATE TABLE IF NOT EXISTS checkin_items (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(100) NOT NULL,
    scheduled_time TIME COMMENT '计划时间',
    icon VARCHAR(50),
    color VARCHAR(20),
    remind BOOLEAN DEFAULT false,
    repeat_type TINYINT DEFAULT 0 COMMENT '0:每天 1:工作日 2:周末 3:自定义 4:间隔',
    repeat_days VARCHAR(20) COMMENT '自定义星期，如1,3,5',
    interval_days INT DEFAULT 1 COMMENT '间隔天数',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_is_active (is_active),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 打卡记录表
CREATE TABLE IF NOT EXISTS checkin_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    item_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    check_date DATE NOT NULL,
    checked_at TIMESTAMP NULL,
    note TEXT,
    UNIQUE KEY uk_item_date (item_id, check_date),
    INDEX idx_user_id (user_id),
    INDEX idx_check_date (check_date),
    FOREIGN KEY (item_id) REFERENCES checkin_items(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 日记表
CREATE TABLE IF NOT EXISTS diaries (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    title VARCHAR(200),
    content TEXT NOT NULL,
    content_tokens TEXT COMMENT '分词后内容，用于搜索',
    mood TINYINT COMMENT '心情1-5',
    weather VARCHAR(20),
    diary_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_diary_date (diary_date),
    FULLTEXT INDEX idx_content_tokens (content_tokens) WITH PARSER ngram,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 日记图片表
CREATE TABLE IF NOT EXISTS diary_images (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    diary_id BIGINT UNSIGNED NOT NULL,
    image_path VARCHAR(500) NOT NULL,
    sort_order INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_diary_id (diary_id),
    FOREIGN KEY (diary_id) REFERENCES diaries(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 完成提示
SELECT 'LifeTrack 数据库初始化完成！' AS message;
