-- ============================================
-- 无人机爱好者交流论坛 - 数据库初始化脚本
-- ============================================

-- 创建数据库
CREATE DATABASE IF NOT EXISTS drone_forum DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE drone_forum;

-- ============================================
-- 1. 用户表
-- ============================================
CREATE TABLE IF NOT EXISTS `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `username` varchar(50) NOT NULL COMMENT '用户名',
  `password` varchar(255) NOT NULL COMMENT '密码',
  `nickname` varchar(50) DEFAULT '' COMMENT '昵称',
  `avatar` varchar(255) DEFAULT '' COMMENT '头像',
  `bio` varchar(500) DEFAULT '' COMMENT '个人简介',
  `drone_model` varchar(100) DEFAULT '' COMMENT '擅长机型',
  `flight_hours` double DEFAULT 0 COMMENT '飞行时长(小时)',
  `flight_area` varchar(200) DEFAULT '' COMMENT '飞行地区',
  `role` tinyint NOT NULL DEFAULT 1 COMMENT '角色 1:普通用户 2:版主 3:管理员',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态 1:正常 0:封禁',
  `post_count` int DEFAULT 0 COMMENT '发帖数',
  `comment_count` int DEFAULT 0 COMMENT '评论数',
  `like_count` int DEFAULT 0 COMMENT '获赞数',
  `favorite_count` int DEFAULT 0 COMMENT '收藏数',
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_username` (`username`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- ============================================
-- 2. 帖子分类表（板块）
-- ============================================
CREATE TABLE IF NOT EXISTS `categories` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL COMMENT '板块名称',
  `description` varchar(200) DEFAULT '' COMMENT '板块描述',
  `icon` varchar(100) DEFAULT '' COMMENT '板块图标',
  `sort` int DEFAULT 0 COMMENT '排序',
  `post_count` int DEFAULT 0 COMMENT '帖子数',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态 1:正常 0:禁用',
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_name` (`name`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='帖子分类表';

-- ============================================
-- 3. 帖子表
-- ============================================
CREATE TABLE IF NOT EXISTS `posts` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(200) NOT NULL COMMENT '帖子标题',
  `content` text NOT NULL COMMENT '帖子内容',
  `user_id` bigint unsigned NOT NULL COMMENT '发帖人ID',
  `category_id` bigint unsigned NOT NULL COMMENT '板块ID',
  `cover_image` varchar(255) DEFAULT '' COMMENT '封面图',
  `drone_model` varchar(100) DEFAULT '' COMMENT '机型标签',
  `tags` varchar(500) DEFAULT '' COMMENT '标签',
  `view_count` int DEFAULT 0 COMMENT '浏览量',
  `like_count` int DEFAULT 0 COMMENT '点赞数',
  `comment_count` int DEFAULT 0 COMMENT '评论数',
  `is_top` tinyint(1) DEFAULT 0 COMMENT '是否置顶',
  `is_essence` tinyint(1) DEFAULT 0 COMMENT '是否精华',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态 1:正常 0:隐藏 -1:删除',
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_category_id` (`category_id`),
  KEY `idx_status` (`status`),
  KEY `idx_deleted_at` (`deleted_at`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='帖子表';

-- ============================================
-- 4. 帖子媒体文件关联表
-- ============================================
CREATE TABLE IF NOT EXISTS `post_media` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `post_id` bigint unsigned NOT NULL COMMENT '帖子ID',
  `type` varchar(20) NOT NULL COMMENT '类型 image/video',
  `url` varchar(255) NOT NULL COMMENT '文件URL',
  `sort` int DEFAULT 0 COMMENT '排序',
  `created_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_post_id` (`post_id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='帖子媒体文件表';

-- ============================================
-- 5. 评论表
-- ============================================
CREATE TABLE IF NOT EXISTS `comments` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `content` text NOT NULL COMMENT '评论内容',
  `post_id` bigint unsigned NOT NULL COMMENT '帖子ID',
  `user_id` bigint unsigned NOT NULL COMMENT '评论人ID',
  `parent_id` bigint unsigned DEFAULT 0 COMMENT '上级评论ID',
  `reply_id` bigint unsigned DEFAULT 0 COMMENT '回复的用户ID',
  `like_count` int DEFAULT 0 COMMENT '点赞数',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态 1:正常 0:删除',
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_post_id` (`post_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_parent_id` (`parent_id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='评论表';

-- ============================================
-- 6. 点赞表
-- ============================================
CREATE TABLE IF NOT EXISTS `likes` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
  `post_id` bigint unsigned DEFAULT 0 COMMENT '帖子ID',
  `comment_id` bigint unsigned DEFAULT 0 COMMENT '评论ID',
  `type` tinyint DEFAULT 1 COMMENT '类型 1:点赞 2:收藏',
  `created_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_post_id` (`post_id`),
  KEY `idx_comment_id` (`comment_id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='点赞表';

-- ============================================
-- 7. 消息通知表
-- ============================================
CREATE TABLE IF NOT EXISTS `messages` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `type` tinyint NOT NULL COMMENT '类型 1:系统通知 2:帖子回复 3:点赞提醒 4:私信',
  `sender_id` bigint unsigned DEFAULT 0 COMMENT '发送者ID',
  `receiver_id` bigint unsigned NOT NULL COMMENT '接收者ID',
  `title` varchar(200) DEFAULT '' COMMENT '标题',
  `content` text COMMENT '内容',
  `post_id` bigint unsigned DEFAULT 0 COMMENT '关联帖子',
  `is_read` tinyint(1) DEFAULT 0 COMMENT '是否已读',
  `created_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_receiver_id` (`receiver_id`),
  KEY `idx_type` (`type`),
  KEY `idx_is_read` (`is_read`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='消息通知表';

-- ============================================
-- 8. 公告表
-- ============================================
CREATE TABLE IF NOT EXISTS `notices` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(200) NOT NULL COMMENT '标题',
  `content` text NOT NULL COMMENT '内容',
  `type` tinyint NOT NULL DEFAULT 1 COMMENT '类型 1:官方公告 2:新规通知 3:安全提醒',
  `user_id` bigint unsigned NOT NULL COMMENT '发布者ID',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态 1:正常 0:隐藏',
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_type` (`type`),
  KEY `idx_status` (`status`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='公告表';

-- ============================================
-- 9. 敏感词表
-- ============================================
CREATE TABLE IF NOT EXISTS `sensitive_words` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `word` varchar(100) NOT NULL COMMENT '敏感词',
  `type` tinyint NOT NULL DEFAULT 1 COMMENT '类型 1:违禁词 2:广告词 3:其他',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态 1:启用 0:禁用',
  `created_at` datetime DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_word` (`word`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='敏感词表';

-- ============================================
-- 初始数据
-- ============================================

-- 插入6个默认板块
INSERT INTO `categories` (`name`, `description`, `icon`, `sort`, `status`, `created_at`, `updated_at`) VALUES
('航拍作品区', '分享你的航拍大片，展示飞行视角的精彩瞬间', 'camera', 1, 1, NOW(), NOW()),
('试飞心得区', '新机试飞报告、飞行体验分享、性能评测', 'rocket', 2, 1, NOW(), NOW()),
('改装教程区', '机架改装、电池改装、天线改装等DIY教程', 'wrench', 3, 1, NOW(), NOW()),
('购机咨询区', '无人机选购建议、配置推荐、购买渠道分享', 'shopping-cart', 4, 1, NOW(), NOW()),
('固件问题求助', '固件升级问题、云台故障、图传问题等技术求助', 'help-circle', 5, 1, NOW(), NOW()),
('赛事活动区', '无人机赛事信息、航拍比赛、飞行活动组织', 'trophy', 6, 1, NOW(), NOW());

-- 插入超级管理员账号（密码: admin123）
-- 密码使用bcrypt加密: $2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iAt6Z5EH
INSERT INTO `users` (`username`, `password`, `nickname`, `role`, `status`, `created_at`, `updated_at`) VALUES
('admin', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iAt6Z5EH', '超级管理员', 3, 1, NOW(), NOW());

-- 插入示例版主账号（密码: mod123）
INSERT INTO `users` (`username`, `password`, `nickname`, `role`, `status`, `created_at`, `updated_at`) VALUES
('moderator', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iAt6Z5EH', '航拍版主', 2, 1, NOW(), NOW());

-- 插入初始敏感词库
INSERT INTO `sensitive_words` (`word`, `type`, `status`, `created_at`, `updated_at`) VALUES
('黑飞', 1, 1, NOW(), NOW()),
('违规飞行', 1, 1, NOW(), NOW()),
('炸机教程', 1, 1, NOW(), NOW()),
('代刷', 2, 1, NOW(), NOW()),
('外挂', 2, 1, NOW(), NOW()),
('广告', 2, 1, NOW(), NOW()),
('加微信', 2, 1, NOW(), NOW()),
('QQ群', 2, 1, NOW(), NOW());

-- 插入示例公告
INSERT INTO `notices` (`title`, `content`, `type`, `user_id`, `status`, `created_at`, `updated_at`) VALUES
('欢迎来到无人机爱好者交流论坛！', '本论坛致力于为广大无人机爱好者提供一个交流、学习、分享的平台。在这里你可以分享航拍作品、交流飞行心得、获取技术帮助。', 1, 1, 1, NOW(), NOW()),
('关于低空飞行新规的提醒', '根据最新规定，请飞友们注意以下事项：\n1. 飞行前请确认所在区域是否为禁飞区\n2. 无人机飞行需提前报备\n3. 请遵守当地飞行 regulations\n4. 建议购买无人机保险', 2, 1, 1, NOW(), NOW()),
('飞行安全小贴士', '为了您的飞行安全，请注意：\n1. 首飞前仔细阅读说明书\n2. 检查电池电量和桨叶状态\n3. 保持视距内飞行\n4. 注意天气条件\n5. 远离人群和建筑物', 3, 1, 1, NOW(), NOW());


-- ============================================
-- 机型资料库 建表SQL
-- 适用于 skyhub 数据库
-- ============================================

-- 机型资料表
CREATE TABLE IF NOT EXISTS `drone_models` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(100) NOT NULL COMMENT '机型名称',
  `brand` VARCHAR(50) NOT NULL COMMENT '品牌',
  `category` VARCHAR(50) NOT NULL COMMENT '分类：航拍机/穿越机/行业机/玩具机',
  `grade` VARCHAR(20) NOT NULL COMMENT '等级：入门/中端/专业/旗舰',
  `price` DOUBLE NOT NULL DEFAULT 0 COMMENT '官方参考价(元)',
  `weight` DOUBLE NOT NULL DEFAULT 0 COMMENT '起飞重量(g)',
  `max_speed` DOUBLE NOT NULL DEFAULT 0 COMMENT '最大飞行速度(km/h)',
  `max_flight_time` INT NOT NULL DEFAULT 0 COMMENT '最大续航(分钟)',
  `max_range` DOUBLE NOT NULL DEFAULT 0 COMMENT '最大遥控距离(km)',
  `max_height` DOUBLE NOT NULL DEFAULT 0 COMMENT '最大飞行高度(m)',
  `camera` VARCHAR(200) DEFAULT '' COMMENT '相机参数',
  `sensor` VARCHAR(200) DEFAULT '' COMMENT '传感器',
  `gps` TINYINT(1) NOT NULL DEFAULT 0 COMMENT 'GPS',
  `obstacle_avoid` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '避障',
  `foldable` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '可折叠',
  `waterproof` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '防水',
  `image` VARCHAR(255) DEFAULT '' COMMENT '产品图',
  `description` TEXT COMMENT '详细描述',
  `tags` VARCHAR(500) DEFAULT '' COMMENT '标签',
  `post_count` INT NOT NULL DEFAULT 0 COMMENT '关联帖子数',
  `user_count` INT NOT NULL DEFAULT 0 COMMENT '持有用户数',
  `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
  `status` INT NOT NULL DEFAULT 1 COMMENT '状态 1:正常 0:下架',
  `created_at` DATETIME(3) DEFAULT NULL,
  `updated_at` DATETIME(3) DEFAULT NULL,
  `deleted_at` DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_drone_models_brand` (`brand`),
  KEY `idx_drone_models_category` (`category`),
  KEY `idx_drone_models_name` (`name`),
  KEY `idx_drone_models_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='机型资料库';

-- 用户持有机型关联表
CREATE TABLE IF NOT EXISTS `user_drones` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `drone_model_id` BIGINT UNSIGNED NOT NULL COMMENT '机型ID',
  `is_primary` TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否主力机型',
  `buy_date` DATE DEFAULT NULL COMMENT '购入日期',
  `flight_hours` DOUBLE NOT NULL DEFAULT 0 COMMENT '该机型飞行时长',
  `notes` VARCHAR(500) DEFAULT '' COMMENT '备注',
  `created_at` DATETIME(3) DEFAULT NULL,
  `updated_at` DATETIME(3) DEFAULT NULL,
  `deleted_at` DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_drones_user_id` (`user_id`),
  KEY `idx_user_drones_drone_model_id` (`drone_model_id`),
  KEY `idx_user_drones_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户持有机型';

-- ============================================
-- 种子数据：预置主流无人机品牌机型
-- ============================================

INSERT INTO `drone_models` (`name`, `brand`, `category`, `grade`, `price`, `weight`, `max_speed`, `max_flight_time`, `max_range`, `max_height`, `camera`, `sensor`, `gps`, `obstacle_avoid`, `foldable`, `waterproof`, `description`, `tags`, `post_count`, `user_count`, `sort`, `status`, `created_at`, `updated_at`) VALUES

-- ====== 大疆 DJI ======
('DJI Mavic 4 Pro', '大疆', '航拍机', '旗舰', 13998, 900, 75.6, 52, 20, 6000, '哈苏相机 4/3 CMOS 2000万像素', '全向避障+TOF+下视', 1, 1, 1, 0, '大疆2025年旗舰航拍无人机，哈苏相机，全向避障，超长续航', '哈苏,4K,旗舰,Mavic', 0, 0, 100, 1, NOW(), NOW()),

('DJI Mavic 3 Pro', '大疆', '航拍机', '旗舰', 9998, 958, 75.6, 43, 15, 6000, '哈苏相机 4/3 CMOS 2000万像素', '全向避障', 1, 1, 1, 0, '三摄系统，哈苏主摄，4K/120fps', '哈苏,三摄,旗舰', 0, 0, 99, 1, NOW(), NOW()),

('DJI Air 3', '大疆', '航拍机', '中端', 6988, 720, 68.4, 46, 20, 6000, '双摄 1/1.3英寸CMOS 4800万像素', '全向避障', 1, 1, 1, 0, '双摄系统，中端旗舰，性价比之选', '双摄,中端,Air', 0, 0, 90, 1, NOW(), NOW()),

('DJI Mini 4 Pro', '大疆', '航拍机', '入门', 4788, 249, 57.6, 34, 20, 500, '1/1.3英寸CMOS 4800万像素', '全向避障', 1, 1, 1, 0, '249g轻量级，无需注册，全向避障', '轻量,249g,入门', 0, 0, 85, 1, NOW(), NOW()),

('DJI Mini 3', '大疆', '航拍机', '入门', 2689, 248, 57.3, 38, 10, 500, '1/1.3英寸CMOS 4800万像素', '下视', 1, 0, 1, 0, '入门级航拍，竖拍模式', '入门,轻量,竖拍', 0, 0, 80, 1, NOW(), NOW()),

('DJI Avata 2', '大疆', '穿越机', '中端', 4288, 377, 96, 23, 13, 500, '1/1.7英寸CMOS 4800万超广角', '下视+TOF', 1, 0, 0, 0, 'FPV沉浸式飞行体验，体感操控', 'FPV,穿越,体感', 0, 0, 75, 1, NOW(), NOW()),

('DJI FPV', '大疆', '穿越机', '专业', 4999, 795, 140, 20, 10, 6000, '1/2.3英寸CMOS 1200万像素', '下视', 1, 0, 0, 0, '竞速穿越机，最高时速140km/h', 'FPV,竞速,穿越', 0, 0, 70, 1, NOW(), NOW()),

('DJI Neo', '大疆', '航拍机', '入门', 1499, 135, 57.6, 18, 6, 500, '1/2英寸CMOS 1200万像素', '下视', 1, 0, 0, 0, '掌上Vlog无人机，手掌起飞', '掌上,vlog,轻量', 0, 0, 65, 1, NOW(), NOW()),

('DJI Inspire 3', '大疆', '行业机', '旗舰', 47999, 3995, 94, 28, 15, 7000, '全画幅 8K CinemaDNG/ProRes', '全向避障+RTK', 1, 1, 1, 0, '影视级航拍，全画幅8K', '全画幅,8K,影视,行业', 0, 0, 60, 1, NOW(), NOW()),

-- ====== 极飞 XAG ======
('极飞 P150', '极飞', '行业机', '专业', 59999, 52000, 10.8, 0, 0, 50, '农业播洒系统', 'RTK+雷达', 1, 0, 0, 1, '农业植保无人机，16L药箱', '农业,植保,行业', 0, 0, 50, 1, NOW(), NOW()),

('极飞 P60', '极飞', '行业机', '入门', 29999, 28000, 8, 0, 0, 30, '农业播洒系统', 'RTK', 1, 0, 0, 1, '入门级农业无人机', '农业,入门,植保', 0, 0, 45, 1, NOW(), NOW()),

('极飞 V50', '极飞', '行业机', '中端', 39999, 35000, 10, 0, 0, 40, '农业播洒+测绘', 'RTK+雷达', 1, 0, 0, 1, '多用途农业无人机', '农业,测绘', 0, 0, 40, 1, NOW(), NOW()),

-- ====== 道通智能 Autel ======
('道通 EVO II Pro V3', '道通智能', '航拍机', '专业', 12999, 1175, 72, 42, 15, 7000, '1英寸CMOS 2000万像素 6K', '全向避障', 1, 1, 1, 0, '1英寸传感器，6K视频，夜景出色', '6K,夜景,专业', 0, 0, 35, 1, NOW(), NOW()),

('道通 EVO Lite+', '道通智能', '航拍机', '中端', 5999, 835, 72, 40, 12, 7000, '1/1.28英寸CMOS 5000万像素', '避障', 1, 1, 1, 0, '5000万像素，性价比之选', '5000万,中端', 0, 0, 30, 1, NOW(), NOW()),

('道通 EVO Nano+', '道通智能', '航拍机', '入门', 3399, 249, 59.5, 28, 10, 500, '1/2英寸CMOS 4800万像素', '三向避障', 1, 1, 1, 0, '249g轻量级，三向避障', '轻量,249g', 0, 0, 25, 1, NOW(), NOW()),

-- ====== FPV穿越机 ======
('BetaFPV Cetus X', 'BetaFPV', '穿越机', '入门', 899, 24, 0, 4, 0.3, 100, 'Caddx Turbo Eos V2', '无', 0, 0, 0, 0, '入门级室内穿越机套装', 'FPV,入门,室内', 0, 0, 20, 1, NOW(), NOW()),

('iFlight Nazgul5 V3', 'iFlight', '穿越机', '中端', 1999, 320, 0, 6, 2, 500, 'GoPro挂载', '无', 0, 0, 0, 0, '5寸竞速穿越机，GoPro挂载', 'FPV,竞速,5寸', 0, 0, 15, 1, NOW(), NOW()),

('GEPRC CineLog35 V2', 'GEPRC', '穿越机', '中端', 2199, 355, 0, 7, 2, 500, 'GoPro挂载', '无', 0, 0, 0, 0, '3.5寸Cine穿越机，平稳拍摄', 'FPV,Cine,拍摄', 0, 0, 10, 1, NOW(), NOW()),

-- ====== 其他品牌 ======
('哈博森 Zini mini', '哈博森', '航拍机', '入门', 999, 245, 57.6, 32, 10, 500, '1/2.6英寸CMOS 4K', '下视', 1, 0, 1, 0, '超低价4K航拍机', '入门,低价,4K', 0, 0, 5, 1, NOW(), NOW()),

('飞米 X8 Mini', '飞米', '航拍机', '入门', 1599, 245, 58.5, 30, 8, 500, '1/2.6英寸CMOS 1200万像素', '下视', 1, 0, 1, 0, '小巧便携，入门航拍', '入门,便携', 0, 0, 3, 1, NOW(), NOW());
