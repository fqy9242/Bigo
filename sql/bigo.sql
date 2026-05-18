/*
 Navicat Premium Data Transfer

 Source Server         : qht
 Source Server Type    : MySQL
 Source Server Version : 90200 (9.2.0)
 Source Host           : localhost:3306
 Source Schema         : bigo

 Target Server Type    : MySQL
 Target Server Version : 90200 (9.2.0)
 File Encoding         : 65001

 Date: 18/05/2026 22:33:58
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for ai_chat_message
-- ----------------------------
DROP TABLE IF EXISTS `ai_chat_message`;
CREATE TABLE `ai_chat_message`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `session_id` bigint NOT NULL,
  `role_type` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `image_url` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_ai_message_session_id`(`session_id` ASC) USING BTREE,
  INDEX `idx_ai_chat_message_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_ai_chat_message_session_id`(`session_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4007 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of ai_chat_message
-- ----------------------------
INSERT INTO `ai_chat_message` VALUES (4001, 3001, 'USER', '帮我解析一下这道关于 TCP 拥塞控制的题。', NULL, 0, '2026-03-28 19:45:30.000', '2026-03-28 19:45:30.000', NULL);
INSERT INTO `ai_chat_message` VALUES (4002, 3001, 'ASSISTANT', '这道题核心考点是慢开始阈值与拥塞避免切换条件。', NULL, 0, '2026-03-28 19:45:30.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `ai_chat_message` VALUES (4003, 3002, 'USER', '数量关系题总是时间不够，有什么刷题策略？', NULL, 0, '2026-03-28 20:34:46.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `ai_chat_message` VALUES (4004, 3002, 'ASSISTANT', '建议先做“可秒杀题”，再做中等计算题，最后处理高耗时题。', NULL, 0, '2026-03-28 20:34:57.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `ai_chat_message` VALUES (4005, 3003, 'USER', '你是什么大模型', '', 0, '2026-05-18 22:29:25.734', '2026-05-18 22:29:25.734', NULL);
INSERT INTO `ai_chat_message` VALUES (4006, 3003, 'ASSISTANT', '你好！我是 **MiMo-v2.5-pro**，由 **小米 MiMo 团队** 开发的大语言模型。\n\n我的主要特点包括：\n- **1T 参数**规模\n- **1M-token** 的超长上下文窗口\n\n很高兴认识你！有什么我可以帮助你的吗？😊', '', 0, '2026-05-18 22:29:30.618', '2026-05-18 22:29:30.618', NULL);

-- ----------------------------
-- Table structure for ai_chat_session
-- ----------------------------
DROP TABLE IF EXISTS `ai_chat_session`;
CREATE TABLE `ai_chat_session`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `title` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `context_bank_id` bigint NULL DEFAULT NULL,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_ai_session_user_id`(`user_id` ASC) USING BTREE,
  INDEX `idx_ai_chat_session_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_ai_chat_session_user_id`(`user_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3004 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of ai_chat_session
-- ----------------------------
INSERT INTO `ai_chat_session` VALUES (3001, 1, 'TCP 拥塞控制解析', 103, 0, '2026-03-28 19:45:30.000', '2026-03-28 19:45:30.000', NULL);
INSERT INTO `ai_chat_session` VALUES (3002, 1, '行测数量关系解题技巧', 101, 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `ai_chat_session` VALUES (3003, 2, 'AI Chat 2026-05-18 22:29:25', NULL, 0, '2026-05-18 22:29:25.722', '2026-05-18 22:29:30.618', NULL);

-- ----------------------------
-- Table structure for auth_token_session
-- ----------------------------
DROP TABLE IF EXISTS `auth_token_session`;
CREATE TABLE `auth_token_session`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `token` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `expires_at` datetime(3) NOT NULL,
  `revoked` tinyint(1) NOT NULL DEFAULT 0,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_auth_token_session_token`(`token` ASC) USING BTREE,
  INDEX `idx_auth_token_user_id`(`user_id` ASC) USING BTREE,
  INDEX `idx_auth_token_expire_at`(`expires_at` ASC) USING BTREE,
  INDEX `idx_auth_token_session_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_auth_token_session_user_id`(`user_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 8 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of auth_token_session
-- ----------------------------
INSERT INTO `auth_token_session` VALUES (1, 3, '802925c569224783a8a484fadac05a865d28dc9c8e604e32bdd62093bb5f7475', '2026-04-10 17:08:51.000', 0, 0, '2026-04-03 17:08:51.000', '2026-04-03 17:08:51.000', NULL);
INSERT INTO `auth_token_session` VALUES (2, 1, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOjEsImlzcyI6ImJpZ28tYmFja2VuZCIsImV4cCI6MTc3OTExMzk0NywiaWF0IjoxNzc4NTA5MTQ3fQ.i2jxpWOPRB0yAEUNmh_h1T4IcLqEik1rtDAUDPeM7sg', '2026-05-18 22:19:07.735', 0, 0, '2026-05-11 22:19:07.735', '2026-05-11 22:19:07.735', NULL);
INSERT INTO `auth_token_session` VALUES (3, 2, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOjIsImlzcyI6ImJpZ28tYmFja2VuZCIsImV4cCI6MTc3OTExNDAxNSwiaWF0IjoxNzc4NTA5MjE1fQ.7dBb5T5ZaibkyNcQ6k99h6kg8_eZZuesS-UMg3TmNS0', '2026-05-18 22:20:15.421', 0, 0, '2026-05-11 22:20:15.421', '2026-05-11 22:20:15.421', NULL);
INSERT INTO `auth_token_session` VALUES (4, 2, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOjIsImlzcyI6ImJpZ28tYmFja2VuZCIsImV4cCI6MTc3OTExNDAzMywiaWF0IjoxNzc4NTA5MjMzfQ.evRN7XOk4tNqhj5XJhlhIzJKULEtniKj9W4Bht5qUEA', '2026-05-18 22:20:33.417', 0, 0, '2026-05-11 22:20:33.418', '2026-05-11 22:20:33.418', NULL);
INSERT INTO `auth_token_session` VALUES (5, 2, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOjIsImlzcyI6ImJpZ28tYmFja2VuZCIsImV4cCI6MTc3OTE1MDU1NCwiaWF0IjoxNzc4NTQ1NzU0fQ.vB-P1cTNb0QY0s2964ishdXnoB9uYfYMdSNDoGhvb9w', '2026-05-19 08:29:14.115', 0, 0, '2026-05-12 08:29:14.116', '2026-05-12 08:29:14.116', NULL);
INSERT INTO `auth_token_session` VALUES (6, 2, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOjIsImlzcyI6ImJpZ28tYmFja2VuZCIsImV4cCI6MTc3OTI4NjA3NiwiaWF0IjoxNzc4NjgxMjc2fQ.gvXd_L-NzZiPCG8rcV0FevGqOerNExfEaUW_h5VEuvk', '2026-05-20 22:07:56.895', 0, 0, '2026-05-13 22:07:56.895', '2026-05-13 22:07:56.895', NULL);
INSERT INTO `auth_token_session` VALUES (7, 2, 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySWQiOjIsImlzcyI6ImJpZ28tYmFja2VuZCIsImV4cCI6MTc3OTcxODMzMSwiaWF0IjoxNzc5MTEzNTMxfQ.-jkXs9sXNg88nPJ8F_WtjujUVGnwzt2k19M8fZlJuu8', '2026-05-25 22:12:11.893', 0, 0, '2026-05-18 22:12:11.893', '2026-05-18 22:12:11.893', NULL);

-- ----------------------------
-- Table structure for course_category
-- ----------------------------
DROP TABLE IF EXISTS `course_category`;
CREATE TABLE `course_category`  (
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `subject_id` bigint NOT NULL,
  `owner_user_id` bigint NOT NULL,
  `name` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `description` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_course_category_owner_user_id`(`owner_user_id` ASC) USING BTREE,
  INDEX `idx_course_category_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_course_category_subject_id`(`subject_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of course_category
-- ----------------------------
INSERT INTO `course_category` VALUES ('2026-05-12 08:29:37.838', '2026-05-12 08:29:37.838', NULL, 1, 1, 2, '第一章', '');
INSERT INTO `course_category` VALUES ('2026-05-13 22:08:19.351', '2026-05-13 22:08:19.351', NULL, 2, 1, 2, '第二章', '');

-- ----------------------------
-- Table structure for course_subject
-- ----------------------------
DROP TABLE IF EXISTS `course_subject`;
CREATE TABLE `course_subject`  (
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `id` bigint NOT NULL AUTO_INCREMENT,
  `owner_user_id` bigint NOT NULL,
  `name` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `description` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_course_subject_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_course_subject_owner_user_id`(`owner_user_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of course_subject
-- ----------------------------
INSERT INTO `course_subject` VALUES ('2026-05-11 22:41:56.932', '2026-05-11 22:41:56.932', NULL, 1, 2, '王道-操作系统', '');

-- ----------------------------
-- Table structure for question_bank
-- ----------------------------
DROP TABLE IF EXISTS `question_bank`;
CREATE TABLE `question_bank`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `owner_user_id` bigint NOT NULL,
  `name` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `description` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `cover_url` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `progress` bigint NOT NULL DEFAULT 0,
  `studied_count` bigint NOT NULL DEFAULT 0,
  `total_count` bigint NOT NULL DEFAULT 0,
  `favorite` tinyint(1) NOT NULL DEFAULT 0,
  `need_review` tinyint(1) NOT NULL DEFAULT 0,
  `status` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `subject_id` bigint NULL DEFAULT NULL,
  `category_id` bigint NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_bank_owner`(`owner_user_id` ASC) USING BTREE,
  INDEX `idx_question_bank_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_question_bank_owner_user_id`(`owner_user_id` ASC) USING BTREE,
  INDEX `idx_question_bank_subject_id`(`subject_id` ASC) USING BTREE,
  INDEX `idx_question_bank_category_id`(`category_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 107 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of question_bank
-- ----------------------------
INSERT INTO `question_bank` VALUES (101, 1, '2026 公务员行测冲刺题库', '覆盖言语理解、数量关系、判断推理、资料分析等核心模块。', 'https://images.unsplash.com/photo-1456324504439-367cee3b3c32', 50, 3, 6, 1, 1, 'IN_PROGRESS', 0, '2026-03-28 19:45:30.000', '2026-03-30 19:17:02.000', NULL, NULL, NULL);
INSERT INTO `question_bank` VALUES (102, 1, '四六级高频词汇与语法', '聚焦高频词汇、长难句、真题语境与翻译写作。', 'https://images.unsplash.com/photo-1455390582262-044cdead277a', 33, 2, 6, 0, 0, 'IN_PROGRESS', 0, '2026-03-28 19:45:30.000', '2026-03-30 18:51:19.000', NULL, NULL, NULL);
INSERT INTO `question_bank` VALUES (103, 1, '计算机网络核心考点', '包含网络分层、IP 子网划分、常用协议与网络安全基础。', 'https://images.unsplash.com/photo-1515879218367-8466d910aaa4', 43, 3, 7, 0, 1, 'IN_PROGRESS', 0, '2026-03-28 19:45:30.000', '2026-03-30 20:52:19.000', NULL, NULL, NULL);
INSERT INTO `question_bank` VALUES (104, 2, '1.1 操作系统的基本概念', '', '', 0, 0, 10, 0, 0, 'DRAFT', 0, '2026-05-12 08:33:50.109', '2026-05-12 08:33:50.109', '2026-05-13 22:08:09.727', 1, 1);
INSERT INTO `question_bank` VALUES (105, 2, '2.1 进程与线程简介', '', '', 0, 0, 75, 0, 0, 'DRAFT', 0, '2026-05-13 22:09:03.029', '2026-05-13 22:09:03.029', NULL, 1, 2);
INSERT INTO `question_bank` VALUES (106, 2, '1.1 操作系统的基本概念', '', '', 0, 0, 11, 0, 0, 'DRAFT', 0, '2026-05-18 17:57:50.535', '2026-05-18 17:57:50.535', NULL, 1, 1);

-- ----------------------------
-- Table structure for question_bank_tag
-- ----------------------------
DROP TABLE IF EXISTS `question_bank_tag`;
CREATE TABLE `question_bank_tag`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `bank_id` bigint NOT NULL,
  `tag_name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_bank_tag_bank_id`(`bank_id` ASC) USING BTREE,
  INDEX `idx_question_bank_tag_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_question_bank_tag_bank_id`(`bank_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1008 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of question_bank_tag
-- ----------------------------
INSERT INTO `question_bank_tag` VALUES (1001, 101, '行政职业能力', 0, '2026-03-28 19:45:30.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `question_bank_tag` VALUES (1002, 101, '冲刺', 0, '2026-03-28 19:45:30.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `question_bank_tag` VALUES (1003, 102, '词汇突破', 0, '2026-03-28 19:45:30.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `question_bank_tag` VALUES (1004, 102, '语法', 0, '2026-03-28 19:45:30.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `question_bank_tag` VALUES (1005, 103, '计算机基础', 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `question_bank_tag` VALUES (1006, 103, '网络', 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `question_bank_tag` VALUES (1007, 104, '408', 0, '2026-05-12 08:33:50.119', '2026-05-12 08:33:50.119', NULL);

-- ----------------------------
-- Table structure for question_item
-- ----------------------------
DROP TABLE IF EXISTS `question_item`;
CREATE TABLE `question_item`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `bank_id` bigint NOT NULL,
  `question_title` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `question_type` varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `question_chapter` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `question_options_json` text CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL,
  `question_analysis` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL,
  `correct_answer` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL,
  `sort_no` bigint NOT NULL DEFAULT 0,
  `completed` tinyint(1) NOT NULL DEFAULT 0,
  `correct_flag` tinyint(1) NULL DEFAULT NULL,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  `sub_questions_json` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL,
  `ai_explanation` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_question_bank_id`(`bank_id` ASC) USING BTREE,
  INDEX `idx_question_item_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_question_item_bank_id`(`bank_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2104 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of question_item
-- ----------------------------
INSERT INTO `question_item` VALUES (1101, 101, '“按图索骥”这一成语最适合用于描述哪种推理偏误？', '单选题', NULL, '[\"以偏概全\",\"机械类比\",\"诉诸权威\",\"循环论证\"]', NULL, 'B', 1, 1, 1, 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1102, 101, '某单位计划将 240 份材料在 5 天内整理完，前 2 天已完成 96 份，后 3 天平均每天至少需整理多少份？', '单选题', NULL, '[\"42\",\"44\",\"46\",\"48\"]', NULL, 'D', 2, 1, 0, 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1103, 101, '判断推理中，若前提为真而结论为假，则该推理一定是无效推理。', '判断题', NULL, '[\"正确\",\"错误\"]', NULL, 'A', 3, 1, 1, 0, '2026-03-30 18:51:19.000', '2026-03-30 19:12:32.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1104, 101, '资料分析中同比增长率的计算公式是？', '单选题', NULL, '[\"(本期-上期)/本期\",\"(本期-上期)/上期\",\"上期/本期\",\"本期/上期\"]', NULL, 'B', 4, 0, NULL, 0, '2026-03-30 18:51:19.000', '2026-03-30 19:17:02.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1105, 101, '数量关系题中“牛吃草模型”常用于哪类问题？', '单选题', NULL, '[\"工程问题\",\"行程问题\",\"循环增长问题\",\"浓度问题\"]', NULL, 'C', 5, 0, NULL, 0, '2026-03-30 18:51:19.000', '2026-03-30 19:17:02.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1106, 101, '多选题示例：下列属于逻辑论证方式的是？', '多选题', NULL, '[\"归纳论证\",\"演绎论证\",\"诉诸情感\",\"类比论证\"]', NULL, 'A,B,D', 6, 0, NULL, 0, '2026-03-30 18:51:19.000', '2026-03-30 19:17:02.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1201, 102, '单词“sustain”最贴近的含义是？', '单选题', NULL, '[\"维持\",\"消耗\",\"打断\",\"拒绝\"]', NULL, 'A', 1, 1, 1, 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1202, 102, '在英语长难句中，which 引导的非限制性定语从句通常用什么标点隔开？', '单选题', NULL, '[\"分号\",\"冒号\",\"逗号\",\"引号\"]', NULL, 'C', 2, 1, 1, 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1203, 102, '填空题：The policy has a significant ____ on young learners.', '填空题', NULL, NULL, NULL, 'impact', 3, 0, NULL, 0, '2026-03-30 18:51:19.000', '2026-03-30 19:12:32.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1204, 102, '“be likely to do” 的正确含义是？', '单选题', NULL, '[\"过去常常\",\"可能会\",\"必须要\",\"不应该\"]', NULL, 'B', 4, 0, NULL, 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1205, 102, '判断题：英语写作中主题句通常放在段首有助于提高逻辑清晰度。', '判断题', NULL, '[\"正确\",\"错误\"]', NULL, 'A', 5, 0, NULL, 0, '2026-03-30 18:51:19.000', '2026-03-30 19:12:32.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (1206, 102, '多选题示例：下列属于并列连词的是？', '多选题', NULL, '[\"and\",\"or\",\"because\",\"but\"]', NULL, 'A,B,D', 6, 0, NULL, 0, '2026-03-30 18:51:19.000', '2026-03-30 19:12:32.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2001, 103, '下列哪项属于传输层协议？', '单选题', NULL, '[\"TCP\",\"HTTP\",\"FTP\",\"DNS\"]', NULL, 'A', 1, 1, 1, 0, '2026-03-28 19:45:30.000', '2026-03-30 20:52:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2002, 103, 'OSI 七层模型', '多选题', NULL, '[\"物理层\",\"数据链路层\",\"会话层\",\"应用层\"]', NULL, 'A,B,C,D', 2, 1, 0, 0, '2026-03-28 19:45:30.000', '2026-03-30 19:59:07.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2003, 103, '下列哪项不属于 TCP/IP 四层模型？', '单选题', NULL, '[\"网络接口层\",\"网际层\",\"会话层\",\"传输层\"]', NULL, 'C', 3, 0, NULL, 0, '2026-03-28 19:45:30.000', '2026-03-30 20:52:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2004, 103, '192.168.1.10/24 的网络地址是？', '单选题', NULL, '[\"192.168.1.0\",\"192.168.0.0\",\"192.168.1.255\",\"192.168.10.0\"]', NULL, 'A', 4, 0, NULL, 0, '2026-03-28 19:45:30.000', '2026-03-30 20:52:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2005, 103, '常用应用层协议分析', '多选题', NULL, '[\"HTTP\",\"DNS\",\"SMTP\",\"TCP\"]', NULL, 'A,B,C', 5, 0, NULL, 0, '2026-03-28 19:45:30.000', '2026-03-30 20:52:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2006, 103, '网络安全基础', '判断题', NULL, '[\"正确\",\"错误\"]', NULL, 'A', 6, 0, NULL, 0, '2026-03-28 19:45:30.000', '2026-03-30 20:52:19.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2007, 103, '111', '单选题', NULL, '[\"1\",\"2\",\"3\",\"4\"]', NULL, 'A', 7, 1, 0, 0, '2026-03-30 15:51:29.000', '2026-03-30 19:59:17.000', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2008, 104, '01. 下列情况中，可能导致死锁的是（ ）。', 'single', '', '[\"进程释放资源\",\"一个进程进入死循环\",\"多个进程竞争资源出现了循环等待\",\"多个进程竞争使用共享型设备\"]', '', '', 1, 1, 0, 0, '2026-05-12 09:32:51.244', '2026-05-12 09:33:03.491', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2009, 104, '02. 在哲学家进餐问题中，若所有哲学家同时拿起左筷子，则发生死锁，因为他们都需要右筷子才能用餐。为了让尽可能多的哲学家可以同时用餐，并且不发生死锁，可以利用信号量PV操作实现同步互斥，下列说法中正确的是（ ）。', 'single', '', '[\"使用信号量进行控制的方法一定可以避免死锁\",\"同时检查两支筷子是否可用的方法可以预防死锁，但是会导致饥饿问题\",\"限制允许拿起筷子的哲学家数量可以预防死锁，它破坏了“循环等待”条件\",\"对哲学家顺序编号，奇数号哲学家先拿左筷子，然后拿右筷子，而偶数号哲学家刚好相反，可以预防死锁，它破坏了“互斥”条件\"]', '', '', 2, 0, NULL, 0, '2026-05-12 09:32:51.245', '2026-05-12 09:32:51.245', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2010, 104, '03. 下列关于进程死锁的描述中，错误的是（ ）。', 'single', '', '[\"若每个进程只能同时申请或拥有一个资源，则不会发生死锁\",\"若多个进程可以无冲突共享访问所有资源，则不会发生死锁\",\"若所有进程的执行严格区分优先级，则不会发生死锁\",\"若进程资源请求之间不存在循环等待，则不会发生死锁\"]', '', '', 3, 0, NULL, 0, '2026-05-12 09:32:51.247', '2026-05-12 09:32:51.247', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2011, 104, '04. 一次分配所有资源的方法可以预防死锁的发生，它破坏死锁4个必要条件中的（ ）。', 'single', '', '[\"互斥\",\"占有并请求\",\"非剥夺\",\"循环等待\"]', '', '', 4, 0, NULL, 0, '2026-05-12 09:32:51.247', '2026-05-12 09:32:51.247', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2012, 104, '05. 系统产生死锁的可能原因是（ ）。', 'single', '', '[\"独占资源分配不当\",\"系统资源不足\",\"进程运行太快\",\"PU内核太多\"]', '', '', 5, 0, NULL, 0, '2026-05-12 09:32:51.248', '2026-05-12 09:32:51.248', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2013, 104, '06. 死锁的避免是根据（ ）采取措施实现的。', 'single', '', '[\"配置足够的系统资源\",\"使进程的推进顺序合理\",\"破坏死锁的四个必要条件之一\",\"防止系统进入不安全状态\"]', '', '', 6, 0, NULL, 0, '2026-05-12 09:32:51.250', '2026-05-12 09:32:51.250', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2014, 104, '07. 死锁预防是保证系统不进入死锁状态的静态策略，其解决办法是破坏产生死锁的四个必要条件之一。下列方法中直接破坏了“循环等待”条件的是（ ）。', 'single', '', '[\"银行家算法\",\"一次性分配策略\",\"剥夺资源法\",\"资源有序分配策略\"]', '', '', 7, 0, NULL, 0, '2026-05-12 09:32:51.250', '2026-05-12 09:32:51.250', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2015, 104, '08. 可以防止系统出现死锁的手段是（ ）。', 'single', '', '[\"用PV操作管理共享资源\",\"使进程互斥地使用共享资源\",\"采用资源静态分配策略\",\"定时运行死锁检测程序\"]', '', '', 8, 0, NULL, 0, '2026-05-12 09:32:51.253', '2026-05-12 09:32:51.253', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2016, 104, '09. 某系统中有三个并发进程都需要四个同类资源，则该系统必然不会发生死锁的最少资源是（ ）。', 'single', '', '[\"9\",\"10\",\"11\",\"12\"]', '', '', 9, 0, NULL, 0, '2026-05-12 09:32:51.255', '2026-05-12 09:32:51.255', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2017, 104, '10. 某系统中共有11台磁带机，X个进程共享此磁带机设备，每个进程最多请求使用3台，则系统必然不会死锁的最大X值是（ ）。', 'single', '', '[\"4\",\"5\",\"6\",\"7\"]', '', '', 10, 0, NULL, 0, '2026-05-12 09:32:51.255', '2026-05-12 09:32:51.255', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2018, 105, '下列关于父进程和子进程的叙述中，正确的是（）。', 'single', '第二章', '[\"为了标志父子关系，可让子进程和父进程拥有相同的PID\",\"父进程和子进程是相互独立的，可以并发执行\",\"撤销子进程时，一定会同时撤销父进程\",\"父进程创建了子进程，要等父进程执行完后，子进程才能执行\"]', '虽然父进程创建了子进程，它们有一定的关系，但仍然是两个不同的进程，拥有各自的PID，选项A错误。父进程和子进程是相互独立的，两个进程可以并发执行，且互不影响，选项B正确，选项D错误。撤销一个进程并不一定会导致另一个进程也被撤销，父进程撤销后，子进程可能有两种状态：①子进程一并被终止；②子进程成为孤儿进程，被init进程领养。子进程撤销不会导致父进程撤销，选项C错误。', 'B', 1, 0, NULL, 0, '2026-05-14 15:01:00.943', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2019, 105, '若一个进程实体由PCB、共享正文段、数据堆段和数据栈段组成，请指出下列C语言程序中的内容及相关数据结构各位于哪一段中。I. 全局赋值变量（） II. 未赋值的局部变量（） III. 函数调用实参传递值（） IV. 用malloc()要求动态分配的存储区（） V. 常量值（如1995，\"string\"）（） VI. 进程的优先级（）', 'single', '第二章', '[\"PCB\",\"正文段\",\"堆段\",\"栈段\"]', 'C语言编写的程序在使用内存时一般分为三个段：正文段（代码和赋值数据段）、数据堆段和数据栈段。二进制代码和常量存放在正文段，动态分配的存储区存放在数据堆段，临时使用的变量存放在数据栈段。由此，我们可以确定全局赋值变量在正文段赋值数据段，未赋值的局部变量和实参传递存在数据栈段，动态内存分配在堆段，常量在正文段，进程的优先级只能在PCB内。', 'B,D,D,C,B,A', 2, 0, NULL, 0, '2026-05-14 15:01:00.947', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2020, 105, '同一程序经过多次创建，运行在不同的数据集上，形成了（）的进程。', 'single', '第二章', '[\"不同\",\"相同\",\"同步\",\"互斥\"]', '进程是程序的一次执行过程，它不仅包括程序的代码，还包括程序的数据和状态。同一个程序经过多次创建，运行在不同的数据集上，会形成不同的进程，它们之间没有必然的联系。', 'A', 3, 0, NULL, 0, '2026-05-14 15:01:00.949', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2021, 105, 'PCB是进程存在的唯一标志，下列（）不属于PCB。', 'single', '第二章', '[\"进程ID\",\"PU状态\",\"堆栈指针\",\"全局变量\"]', '进程实体主要是代码、数据和PCB。因此，要清楚了解PCB内所含的数据结构内容，主要有四大类：进程标志信息、进程控制信息、进程资源信息、CPU现场信息。由此可知，全局变量与PCB无关，而只与用户代码有关。', 'D', 4, 0, NULL, 0, '2026-05-14 15:01:00.950', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2022, 105, '一个计算机系统中，进程的最大数量主要受到（）限制。', 'single', '第二章', '[\"内存大小\",\"用户数目\",\"打开的文件数\",\"外部设备数量\"]', '进程的创建和运行需要占用内存空间，包括PCB、代码段、数据段、堆栈等；系统可用内存总量直接决定了可同时存在的最大进程数量，若内存不足，则无法为新进程分配所需空间，选项A正确。用户数目仅影响登录会话数，打开的文件数和外部设备数量分别约束I/O资源的使用。', 'A', 5, 0, NULL, 0, '2026-05-14 15:01:00.951', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2023, 105, '进程创建完成后会进入一个序列，这个序列称为（）。', 'single', '第二章', '[\"阻塞队列\",\"挂起序列\",\"就绪队列\",\"运行队列\"]', '我们先要考虑创建进程的过程，当该进程所需的资源分配完成而只等CPU时，进程的状态就是就绪态，因此所有的就绪PCB一般以链表方式链成一个序列，称为就绪队列。', 'C', 6, 0, NULL, 0, '2026-05-14 15:01:00.952', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2024, 105, '进程自身决定（）。', 'single', '第二章', '[\"从运行态到阻塞态\",\"从运行态到就绪态\",\"从就绪态到运行态\",\"从阻塞态到就绪态\"]', '进程在运行过程中，若主动执行如read()、wait()等系统调用，以请求I/O操作或等待资源，会自行触发从运行态到阻塞态的转换，选项A正确。而其他状态的转换均由内核控制：运行态转为就绪态通常由时间片耗尽或高优先级进程抢占引起，就绪态转换为运行态由调度程序决定，阻塞态转换为就绪态则依赖外部事件（如I/O完成）触发。这些转换均非进程自身所能决定。', 'A', 7, 0, NULL, 0, '2026-05-14 15:01:00.954', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2025, 105, '下列关于原语操作的叙述中，错误的是（）。', 'single', '第二章', '[\"操作系统使用原语对进程进行管理和控制\",\"原语在执行过程中不允许被中断\",\"原语在内核态下执行，常驻内存\",\"原语被定义为“原子操作”，意思是其执行速度非常快\"]', '原语是由若干条指令组成的、用于实现某个特定功能的程序段。它与一般的程序的区别如下：它是“原子操作”，即一个操作中的所有动作要么全做，要么全不做，在执行过程中不允许被中断，因此“原子操作”并不是指执行速度快，选项D错误。对进程的管理和控制功能是通过各种原语实现的，如创建原语等。原语是操作系统内核的组成部分，它常驻内存，且在内核态下执行。', 'D', 8, 0, NULL, 0, '2026-05-14 15:01:00.955', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2026, 105, '下列进程间通信方式中，数据传输速度最快的是（）。', 'single', '第二章', '[\"消息传递\",\"信号量\",\"共享内存\",\"管道\"]', '共享内存是最快的进程间数据传输方式，它允许多个进程直接访问同一块物理内存区域，无须内核参与数据拷贝，也避免了用户态与内核态之间的模式切换；而消息传递和管道均需通过内核中转，数据传输过程涉及两次数据拷贝（用户→内核→用户）和两次模式切换，开销显著；信号量并非数据传输机制，仅用于同步与互斥，不能传递数据，故选项C正确。', 'C', 9, 0, NULL, 0, '2026-05-14 15:01:00.958', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2027, 105, '信箱通信是一种（）通信方式。', 'single', '第二章', '[\"直接通信\",\"间接通信\",\"低级通信\",\"信号量\"]', '信箱通信属于消息传递中的间接通信方式，因为信箱通信借助于收发双方进程之外的共享数据结构作为通信中转，发送方和接收方不直接建立联系，没有处理时间上的限制，发送方可以在任何时间发送信息，接收方也可以在任何时间接收信息。', 'B', 10, 0, NULL, 0, '2026-05-14 15:01:00.959', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2028, 105, '下列关于信号发送和处理的描述中，错误的是（）。', 'single', '第二章', '[\"一个进程可以给自己发送信号\",\"操作系统的内核可以给进程发送信号\",\"操作系统的内核对每种信号都有默认处理程序\",\"用户可以对每种信号自定义处理函数\"]', '有些信号是不能被用户自定义处理函数的，只能执行操作系统默认的处理程序，选项D错误。', 'D', 11, 0, NULL, 0, '2026-05-14 15:01:00.962', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2029, 105, '下列关于信号的处理的描述中，错误的是（）。', 'single', '第二章', '[\"当进程从内核态转换为用户态时，会检查是否有待处理的信号\",\"当进程从用户态转换为内核态时，也会检查是否有待处理的信号\",\"操作系统对某些信号的处理是可以忽略的\",\"操作系统允许进程通过系统调用，自定义某些信号的处理程序\"]', '信号的处理时机只会在进程从内核态转换为用户态时。当进程从用户态转换为内核态时，不会检查是否有待处理的信号，选项B错误。操作系统对某些信号的默认处理可能就是忽略。', 'B', 12, 0, NULL, 0, '2026-05-14 15:01:00.963', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2030, 105, '下面的叙述中，正确的是（）。', 'single', '第二章', '[\"引入线程后，处理器只能在线程间切换\",\"引入线程后，处理器仍在进程间切换\",\"线程的切换，不会引起进程的切换\",\"线程的切换，可能引起进程的切换\"]', '在同一进程中，线程的切换不会引起进程的切换。当从一个进程中的线程切换到另一个进程中的线程时，才会引起进程的切换，因此选项A、B、C错误。', 'D', 13, 0, NULL, 0, '2026-05-14 15:01:00.963', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2031, 105, '下列关于线程的叙述中，正确的是（）。', 'single', '第二章', '[\"线程包含CPU现场，可以独立执行程序\",\"每个线程都有自己独立的地址空间\",\"每个进程只能包含一个线程\",\"同一进程中的线程间通信也必须使用系统调用函数\"]', '线程的CPU现场是指线程运行时所需的一组寄存器的值，包括程序计数器、状态寄存器、通用寄存器和栈指针等。当线程切换时，操作系统会保存当前线程的CPU现场，并恢复下一个线程的CPU现场。线程是CPU调度的基本单位，当然可以独立执行程序，选项A正确。线程没有独立的地址空间，它共享其所属进程的空间，选项B错误。进程可以创建多个线程，选项C错误。同一个进程中的线程间通信可以直接通过它们共享的存储空间，选项D错误。', 'A', 14, 0, NULL, 0, '2026-05-14 15:01:00.964', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2032, 105, '下面的叙述中，正确的是（）。', 'single', '第二章', '[\"线程是比进程更小的能独立运行的基本单位，可以脱离进程独立运行\",\"引入线程可提高程序并发执行的程度，可进一步提高系统效率\",\"线程的引入增加了程序执行时的时空开销\",\"一个进程一定包含多个线程\"]', '线程是进程内一个相对独立的执行单元，但不能脱离进程单独运行，只能在进程中运行。引入线程是为了减少程序执行时的时空开销。一个进程可包含一个或多个线程。', 'B', 15, 0, NULL, 0, '2026-05-14 15:01:00.974', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2033, 105, '下面的叙述中，正确的是（）。', 'single', '第二章', '[\"同一进程内的线程可并发执行，不同进程的线程只能串行执行\",\"同一进程的线程只能串行执行，不同进程的线程可并发执行\",\"同一进程或不同进程内的线程都只能串行执行\",\"同一进程或不同进程内的线程都可以并发执行\"]', '同一个进程或不同进程内的线程可以并发执行，并发是指多个线程在一段时间内交替执行，而不一定是同时执行。在多核CPU中，同一个进程或不同进程内的线程可以并行执行，并行是指多个线程在同一时刻同时执行。若实现了并行，则一定也实现了并发。', 'D', 16, 0, NULL, 0, '2026-05-14 15:01:00.975', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2034, 105, '下列选项中，（）不是线程的优点。', 'single', '第二章', '[\"提高系统并发性\",\"节约系统资源\",\"切换开销小\",\"增强进程安全性\"]', '线程相比进程的核心优势体现在粒度更细与开销更小上：一个进程可包含多个线程并发执行，提高系统并发性；线程不拥有独立的内存空间，仅需少量私有数据结构，资源占用远低于进程；线程切换无须切换地址空间，仅保存和恢复少量上下文，开销更低；但因为线程共享进程资源，一个线程出错可能影响整个进程，无法增强进程安全性，选项D错误。', 'D', 17, 0, NULL, 0, '2026-05-14 15:01:00.976', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2035, 105, '下列关于进程和线程的说法中，正确的是（）。', 'single', '第二章', '[\"一个进程可以包含一个或多个线程，一个线程可以属于一个或多个进程\",\"多线程技术具有明显的优越性，如速度快、通信简便、设备并行性高等\",\"由于线程不作为资源分配单位，线程之间可以无约束地并行执行\",\"线程也称轻量级进程，因为线程都比进程小\"]', '一个进程可以包含一个或多个线程，但一个线程只能属于一个进程，选项A错误。线程共享进程的资源，但线程之间不能无约束地并行执行。因为线程之间还需要进行同步和互斥，以免造成数据的不一致和冲突，选项C错误。线程也称轻量级进程，但并不能说所有线程都比进程小，选项D错误。', 'B', 18, 0, NULL, 0, '2026-05-14 15:01:00.977', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2036, 105, '在下列描述中，（）并不是多线程系统的特长。', 'single', '第二章', '[\"利用线程并行地执行矩阵乘法运算\",\"Web服务器利用线程响应HTTP请求\",\"键盘驱动程序为每个正在运行的应用配备一个线程，用以响应应该用的键盘输入\",\"基于GUI的调试程序用不同的线程分别处理用户输入、计算和跟踪等操作\"]', '整个系统只有一个键盘，而且键盘输入是人的操作，速度比较慢，完全可以使用一个线程来处理整个系统的键盘输入。', 'C', 19, 0, NULL, 0, '2026-05-14 15:01:00.978', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2037, 105, '在进程转换时，下列（）转换是不可能发生的。', 'single', '第二章', '[\"就绪态→运行态\",\"运行态→就绪态\",\"运行态→阻塞态\",\"阻塞态→运行态\"]', '阻塞态的进程在获得所需资源时只能由阻塞态转换为就绪态，并插入就绪队列，而不能直接转换为运行态。', 'D', 20, 0, NULL, 0, '2026-05-14 15:01:00.979', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2038, 105, '当（）时，进程从执行状态转换为就绪态。', 'single', '第二章', '[\"进程被调度程序选中\",\"时间片到时\",\"等待某一事件\",\"等待的事件发生\"]', '进程的时间片到时间后，系统会暂停其执行，并将其从运行态转换为就绪态，等待下一次被调度，选项B正确。进程被调度程序选中时，就从就绪态转换为执行状态；等待某一事件时，进程由执行状态转换为阻塞态；等待的事件发生时，进程由阻塞态转换为就绪态。', 'B', 21, 0, NULL, 0, '2026-05-14 15:01:00.983', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2039, 105, '两个合作进程（Cooperating Processes）无法利用（）交换数据。', 'single', '第二章', '[\"文件系统\",\"共享内存\",\"全局变量\",\"管道\"]', '不同的进程拥有不同的代码段和数据段，全局变量是对同一进程而言的，在不同的进程中是不同的变量，没有任何联系，所以不能用于交换数据。此题也可用排除法做，选项A、B、D均是课本上所讲的。管道是一种文件。', 'C', 22, 0, NULL, 0, '2026-05-14 15:01:00.984', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2040, 105, '以下可能导致一个进程从运行态变为就绪态的事件是（ ）。', 'single', '第二章', '[\"一次 I/O 操作结束\",\"运行进程需做 I/O 操作\",\"运行进程结束\",\"出现了比现在进程优先级更高的进程\"]', '一次 I/O 操作结束会使进程由运行态转换到就绪态。运行进程需做 I/O 操作会转换为阻塞态。运行进程结束会转换为终止态。出现更高优先级的进程，若采用可抢占调度，则会转换为就绪态，但题目问“可能导致”的事件，通常考虑普遍情况，而 I/O 结束是典型的事件，选项 D 也是可能事件，但答案材料1解析中未提及 D 选项，根据原题及常见教材，导致进程从运行态变为就绪态的典型事件是时间片用完或 I/O 完成等，本题答案材料1的解析未明确，根据原题选项和常见情况，A 选项是正确描述。', 'A', 23, 0, NULL, 0, '2026-05-14 15:01:00.987', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2041, 105, '（ ）必会引起进程切换。', 'single', '第二章', '[\"一个进程创建后，进入就绪态\",\"一个进程从运行态变为就绪态\",\"一个进程从阻塞态变为就绪态\",\"以上答案都不对\"]', '一个进程从运行态变为就绪态，CPU 将执行其他进程，必然引起进程切换。其他选项不一定引起切换。', 'B', 24, 0, NULL, 0, '2026-05-14 15:01:00.991', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2042, 105, '进程处于（ ）时，它处于非阻塞态。', 'single', '第二章', '[\"等待从键盘输入数据\",\"等待协作进程的一个信号\",\"等待操作系统分配 CPU 时间\",\"等待网络数据进入内存\"]', '等待操作系统分配 CPU 时间是进程就绪态的特征，属于非阻塞态。其他选项均为等待事件发生，属于阻塞态。', 'C', 25, 0, NULL, 0, '2026-05-14 15:01:00.992', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2043, 105, '一个进程被唤醒，意味着（ ）。', 'single', '第二章', '[\"该进程可以重新竞争 CPU\",\"优先级变大\",\"PCB 移动到就绪队列之首\",\"进程变为运行态\"]', '进程被唤醒表示其等待的事件已发生，它将从阻塞态转换为就绪态，可以重新竞争 CPU。唤醒不直接改变优先级，不一定移动到队首，也不一定立即运行。', 'A', 26, 0, NULL, 0, '2026-05-14 15:01:00.993', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2044, 105, '进程创建时，不需要做的是（ ）。', 'single', '第二章', '[\"填写一个该进程的进程表项\",\"分配该进程适当的内存\",\"将该进程插入就绪队列\",\"为该进程分配 CPU\"]', '进程创建时，需要分配内存、填写进程控制块、加入就绪队列等待调度，但分配 CPU 是由调度程序在进程被调度时完成的，创建时不需要。', 'D', 27, 0, NULL, 0, '2026-05-14 15:01:00.993', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2045, 105, '下面关于用户级线程和内核级线程的描述中，错误的是（ ）。', 'multi', '第二章', '[\"采用轮转调度算法，进程中设置内核级线程和用户级线程的效果完全不同\",\"跨进程的用户级线程调度也不需要内核参与，控制简单\",\"用户级线程可以在任何操作系统中运行\",\"若系统中只有用户级线程，则 CPU 的调度对象是进程\"]', 'A错误：在轮转调度下，调度对象是进程，进程中设置内核级线程或用户级线程，对进程调度本身影响不大。C错误：用户级线程的实现依赖于操作系统提供的线程库或机制，并非在任何操作系统中都能运行。B和D正确。', 'A,C', 28, 0, NULL, 0, '2026-05-14 15:01:00.994', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2046, 105, '在内核级线程相对于用户级线程的优点的如下描述中，错误的是（ ）。', 'multi', '第二章', '[\"同一进程内的线程切换，系统开销小\",\"当内核线程阻塞时，同一进程中的其他内核级线程仍可被调度\",\"内核级线程的程序实体可以在内核态运行\",\"对多处理器系统，核心可以同时调度同一进程的多个线程并行运行\"]', 'A错误：内核级线程的切换需要在内核模式下进行，涉及用户态和内核态的切换以及内核数据结构的维护，系统开销较大。B、C、D均是内核级线程的优点。', 'A', 29, 0, NULL, 0, '2026-05-14 15:01:01.000', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2047, 105, '下列关于用户级线程相对于内核级线程的优点的描述中，错误的是（ ）。', 'multi', '第二章', '[\"一个线程阻塞不影响另一个线程的运行\",\"线程的调度不需要内核直接参与，控制简单\",\"线程切换代价小\",\"允许每个进程定制自己的调度算法，线程管理比较灵活\"]', 'A错误：用户级线程由进程管理，一个用户级线程阻塞会导致整个进程阻塞，从而影响进程内其他线程的运行。B、C、D均是用户级线程的优点。', 'A', 30, 0, NULL, 0, '2026-05-14 15:01:01.001', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2048, 105, '下列关于用户级线程的优点的描述中，不正确的是（ ）。', 'multi', '第二章', '[\"线程切换不需要切换到内核态\",\"支持不同的应用程序采用不同的调度算法\",\"在不同操作系统上不经修改就可直接运行\",\"同一个进程内的多个线程可以同时调度到多个处理器上执行\"]', 'D不正确：用户级线程的调度对操作系统内核是透明的，操作系统只能看到进程，无法感知进程内部的线程，因此不能将同一进程的多个用户级线程调度到多个处理器上并行执行。A、B、C是用户级线程的优点。', 'D', 31, 0, NULL, 0, '2026-05-14 15:01:01.002', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2049, 105, '下列选项中，可能导致用户级线程切换的事件是（ ）。', 'single', '第二章', '[\"系统调用\",\"I/O 请求\",\"异常处理\",\"线程同步\"]', '用户级线程的切换由用户程序自己控制。线程同步（如互斥、等待条件变量）需要线程协调，可能导致线程切换，这种切换在用户空间完成。系统调用、I/O请求、异常处理都涉及内核态切换，会导致整个进程阻塞，而不是仅用户级线程切换。', 'D', 32, 0, NULL, 0, '2026-05-14 15:01:01.002', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2050, 105, '下列关于用户级线程的描述中，错误的是（ ）。', 'multi', '第二章', '[\"用户级线程由线程库进行管理\",\"用户级线程只有在创建和调度时需要内核的干预\",\"操作系统无法直接调度用户级线程\",\"线程库中线程的切换不会导致进程切换\"]', 'B错误：用户级线程的创建和调度都不需要内核的干预，完全在用户空间由线程库实现。A、C、D正确。', 'B', 33, 0, NULL, 0, '2026-05-14 15:01:01.004', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2051, 105, '下面的说法中，正确的是（ ）。', 'multi', '第二章', '[\"不论是系统支持的线程还是用户级线程，其切换都需要内核的支持\",\"线程是资源分配的单位，进程是调度和分派的单位\",\"不管系统中是否有线程，进程都是拥有资源的独立单位\",\"在引入线程的系统中，进程仍是资源调度和分派的基本单位\"]', 'C正确：进程始终是拥有资源（如内存、文件句柄等）的独立单位。A错误：用户级线程切换无需内核支持。B错误：进程是资源分配的单位，线程是调度和分派的单位。D错误：在引入线程的系统中，线程是调度的基本单位，进程是资源分配的基本单位。', 'C', 34, 0, NULL, 0, '2026-05-14 15:01:01.005', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2052, 105, '在多对一的线程模型中，当一个多线程进程中的某个线程被阻塞后，（ ）。', 'single', '第二章', '[\"该进程的其他线程仍可继续运行\",\"整个进程都将阻塞\",\"该阻塞线程将被撤销\",\"该阻塞线程将永远不可能再执行\"]', '在多对一模型中，多个用户级线程映射到一个内核线程。内核只感知进程，当其中一个线程阻塞时，内核线程被阻塞，导致整个进程及其所有用户级线程都被阻塞。', 'B', 35, 0, NULL, 0, '2026-05-14 15:01:01.006', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2053, 105, '并发性较好的多线程模型有（ ）。\nⅠ. 一对一模型 Ⅱ. 多对一模型 Ⅲ. 多对多模型', 'multi', '第二章', '[\"仅 Ⅰ\",\"Ⅰ 和 Ⅱ\",\"Ⅰ 和 Ⅲ\",\"Ⅰ、Ⅱ 和 Ⅲ\"]', '一对一模型和多对多模型能充分利用内核级线程，支持并发执行，具有较好的并发性。多对一模型中，一个内核线程阻塞会导致整个进程阻塞，并发性差。', 'C', 36, 0, NULL, 0, '2026-05-14 15:01:01.007', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2054, 105, '下列关于多对一模型的叙述中，错误的是（ ）。', 'judge', '第二章', '[\"正确\",\"错误\"]', '原题选项描述了多对一模型的特点，答案材料2解析中说明“多对一模型中的线程切换不会导致进程切换，而是在用户空间进行的”，但未直接评价选项对错。综合内容，多对一模型下，进程的用户级线程由进程自己管理（B对），线程切换会导致进程切换（C错，应是不会导致），一个线程的系统调用会导致整个进程阻塞（D对）。由于解析未明确指出C是错误叙述，根据选项内容和知识判断，C选项描述错误。题目要求判断叙述错误的是，则答案为A（正确，指存在错误叙述）。', 'A', 37, 0, NULL, 0, '2026-05-14 15:01:01.009', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2055, 105, '【2010 统考真题】下列选项中，导致创建新进程的操作是（ ）。\nⅠ. 用户登录成功 Ⅱ. 设备分配 Ⅲ. 启动程序执行', 'multi', '第二章', '[\"仅 Ⅰ 和 Ⅱ\",\"仅 Ⅱ 和 Ⅲ\",\"仅 Ⅰ 和 Ⅲ\",\"Ⅰ、Ⅱ、Ⅲ\"]', '创建进程的典型事件包括：用户登录（Ⅰ）、启动程序执行（Ⅲ）。设备分配（Ⅱ）是操作系统为已存在的进程分配资源，不会创建新进程。', 'C', 38, 0, NULL, 0, '2026-05-14 15:01:01.010', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2056, 105, '【2011 统考真题】在支持多线程的系统中，进程 P 创建的若干线程不能共享的是（ ）。', 'single', '第二章', '[\"进程 P 的代码段\",\"进程 P 中打开的文件\",\"进程 P 的全局变量\",\"进程 P 中某线程的栈指针\"]', '线程的栈指针是线程私有的，用于维护线程的运行时栈，属于线程上下文，不能被同进程的其他线程共享。代码段、打开的文件、全局变量均属于进程资源，可被进程内所有线程共享。', 'D', 39, 0, NULL, 0, '2026-05-14 15:01:01.010', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2057, 105, '【2012 统考真题】下列关于进程和线程的叙述中，正确的是（ ）。', 'single', '第二章', '[\"不管系统是否支持线程，进程都是资源分配的基本单位\",\"线程是资源分配的基本单位，进程是调度的基本单位\",\"系统级线程和用户级线程的切换都需要内核的支持\",\"同一进程中的各个线程拥有各自不同的地址空间\"]', 'A正确：进程始终是资源分配的基本单位。B错误：线程是调度的基本单位，进程是资源分配的基本单位。C错误：用户级线程的切换不需要内核支持。D错误：同一进程中的所有线程共享该进程的地址空间。', 'A', 40, 0, NULL, 0, '2026-05-14 15:01:01.012', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2058, 105, '【2014 统考真题】一个进程的读磁盘操作完成后，操作系统针对该进程必做的是（ ）。', 'single', '第二章', '[\"修改进程状态为就绪态\",\"降低进程优先级\",\"给进程分配用户内存空间\",\"增加进程时间片大小\"]', '进程请求 I/O（如读磁盘）会阻塞。I/O 完成后，进程等待的事件发生，操作系统将其从阻塞态唤醒，修改为就绪态，等待调度。其他选项不是必然操作。', 'A', 41, 0, NULL, 0, '2026-05-14 15:01:01.013', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2059, 105, '【2014 统考真题】下列关于管道（Pipe）通信的叙述中，正确的是（ ）。', 'single', '第二章', '[\"一个管道可实现双向数据传输\",\"管道的容量仅受磁盘容量大小限制\",\"进程对管道进行读操作和写操作都可能被阻塞\",\"一个管道只能有一个读进程或一个写进程对其操作\"]', '管道是半双工通信，数据单向流动（A错）。管道是内存缓冲区，容量受内存限制（B错）。读写操作可能因缓冲区空或满而被阻塞（C对）。一个管道可以有多个读写进程，但可能引起竞争（D错）。', 'C', 42, 0, NULL, 0, '2026-05-14 15:01:01.013', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2060, 105, '【2015 统考真题】下列选项中，会导致进程从运行态变为就绪态的事件是（ ）。', 'single', '第二章', '[\"执行 P(wait) 操作\",\"申请内存失败\",\"启动 I/O 设备\",\"被高优先级进程抢占\"]', '被高优先级进程抢占是导致进程从运行态变为就绪态的典型事件。P(wait) 操作可能因资源不足阻塞。申请内存失败可能阻塞。启动 I/O 设备可能导致进程阻塞。', 'D', 43, 0, NULL, 0, '2026-05-14 15:01:01.014', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2061, 105, '关于进程状态转换的说法：\nⅠ. 进程等待某资源为可用（不包括 CPU）或等待输入/输出完成均会进入阻塞态。\nⅡ. 进程退出临界区后，之前因需要进入该临界区而被阻塞的有关进程会被唤醒。\nⅢ. 当前进程的时间片用完后进入就绪队列等待重新调度，优先级最高的进程获得 CPU 资源就从就绪态变成运行态。\n正确的说法有（ ）。', 'multi', '第二章', '[\"Ⅰ 和 Ⅱ\",\"Ⅱ 和 Ⅲ\",\"Ⅰ 和 Ⅲ\",\"Ⅰ、Ⅱ 和 Ⅲ\"]', 'Ⅰ正确：进程等待非 CPU 资源（如 I/O）可用时，进入阻塞态。Ⅱ正确：一个进程离开临界区，会释放锁，唤醒等待该锁的其他阻塞进程。Ⅲ错误：优先级最高的进程获得 CPU 是调度策略，但不一定直接“就从就绪态变成运行态”，中间可能还有其他环节，且该说法不够严谨。', 'A', 44, 0, NULL, 0, '2026-05-14 15:01:01.015', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2062, 105, '【2018统考真题】下列选项中，可能导致当前进程 P 阻塞的事件是（ ）。\nI. 进程 P 申请临界资源\nII. 进程 P 从磁盘读数据\nIII. 系统将 CPU 分配给高优先权的进程', 'single', '第二章', '[\"仅 I\",\"仅 II\",\"仅 I、II\",\"I、II、III\"]', '', '', 45, 0, NULL, 0, '2026-05-14 15:01:01.016', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2063, 105, '【2019统考真题】下列选项中，可能将进程唤醒的事件是（ ）。\nI. I/O 结束    II. 某进程退出临界区    III. 当前进程的时间片用完', 'single', '第二章', '[\"仅 I\",\"仅 III\",\"仅 I、II\",\"I、II、III\"]', '', '', 46, 0, NULL, 0, '2026-05-14 15:01:01.021', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2064, 105, '【2019统考真题】下列关于线程的描述中，错误的是（ ）。', 'single', '第二章', '[\"内核级线程的调度由操作系统完成\",\"操作系统为每个用户级线程建立一个线程控制块\",\"用户级线程间的切换比内核级线程间的切换效率高\",\"用户级线程可以在不支持内核级线程的操作系统上实现\"]', '应用程序没有进行内核级线程管理的代码，只有一个到内核级线程的编程接口，内核为进程及其内部的每个线程维护上下文信息，调度也是在内核中由操作系统完成的，选项A正确。用户级线程的控制块是由用户空间的库函数维护的，操作系统并不知道用户级线程的存在，用户级线程的控制块一般存放在用户空间的数据结构中，如链表或数组，由用户空间的线程库来管理。操作系统只为每个进程建立一个进程控制块，但操作系统只能看到进程，而看不到用户级线程，所以不会为每个用户级线程建立一个线程控制块，选项B错误。用户级线程的切换可以在用户空间完成，内核级线程的切换需要操作系统帮助进行调度，因此用户级线程的切换效率更高，选项C正确。用户级线程的管理工作可以只在用户空间中进行，因此可以在不支持内核级线程的操作系统上实现，选项D正确。', 'B', 47, 0, NULL, 0, '2026-05-14 15:01:01.023', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2065, 105, '【2020统考真题】下列关于父进程与子进程的叙述中，错误的是（ ）。', 'single', '第二章', '[\"父进程与子进程可以并发执行\",\"父进程与子进程共享虚拟地址空间\",\"父进程与子进程有不同的进程控制块\",\"父进程与子进程不能同时使用同一临界资源\"]', '父进程与子进程当然可以并发执行，选项A正确。父进程可与子进程共享一部分资源，但不能共享虚拟地址空间，在创建子进程时，会为子进程分配资源，如虚拟地址空间等，选项B错误。临界资源一次只能为一个进程所用，选项D正确。进程控制块（PCB）是进程存在的唯一标志，每个进程都有自己的PCB，选项C正确。', 'B', 48, 0, NULL, 0, '2026-05-14 15:01:01.024', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2066, 105, '【2021统考真题】下列操作中，操作系统在创建新进程时，必须完成的是（ ）。\nI. 申请空白的进程控制块    II. 初始化进程控制块    III. 设置进程状态为运行态', 'single', '第二章', '[\"仅 I\",\"仅 I、II\",\"仅 I、III\",\"I、II、III\"]', '操作系统感知进程的唯一方式是通过进程控制块（PCB），所以创建一个新进程就是为其申请一个空白的进程控制块 并且初始化一些必要的进程信息 如初始化进程标志信息.初始化CPU状态信息、设置进程优先级等。说法 I、II 正确。创建一个进程时，一般会为其分配除 CPU 外的大多数资源，所以一般将其设置为就绪态，让它等待调度程序的调度。', 'B', 49, 0, NULL, 0, '2026-05-14 15:01:01.025', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2067, 105, '【2022统考真题】下列事件或操作中，可能导致进程 P 由运行态变为阻塞态的是（ ）。\nI. 进程 P 读文件    II. 进程 P 的时间片用完\nIII. 进程 P 申请外设    IV. 进程 P 执行信号量的 wait()操作', 'single', '第二章', '[\"仅 I、IV\",\"仅 II、III\",\"仅 III、IV\",\"仅 I、III、IV\"]', '进程 P 读文件时，进程从运行态进入阻塞态，等待磁盘 I/O 完成，说法 I 正确。进程 P 的时间片用完，导致进程从运行态进入就绪态，转入就绪队列等待下次被调度，说法 II 错误。进程 P 申请外设，若外设是独占设备且正在被其他进程使用，则进程 P 从运行态进入阻塞态，等待系统分配外设，说法 III 正确。进程 P 执行信号量的 wait() 操作，若信号量的值小于或等于 0，则进程进入阻塞态，等待其他进程用 signal() 操作唤醒，说法 IV 正确。', 'D', 50, 0, NULL, 0, '2026-05-14 15:01:01.032', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2068, 105, '【2023统考真题】下列操作完成时，导致 CPU 从内核态转换为用户态的是（ ）。', 'single', '第二章', '[\"阻塞进程\",\"执行 CPU 调度\",\"唤醒进程\",\"执行系统调用\"]', '操作系统通过执行软中断指令陷入内核态执行系统调用，系统调用执行完成后，恢复被中断的进程或设置新进程的 CPU 现场，然后返回被中断进程或新进程。只有系统调用是用户进程调用内核功能，CPU 从用户态切换到内核态，执行完后再返回到用户态。选项 A、B、C 的操作都是在内核态进行的，执行前后都可能处在内核态，只有中断返回时才切换为用户态。', 'D', 51, 0, NULL, 0, '2026-05-14 15:01:01.032', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2069, 105, '【2023统考真题】下列由当前线程引起的事件或执行的操作中，可能导致该线程由运行态变为就绪态的是（ ）。', 'single', '第二章', '[\"键盘输入\",\"缺页异常\",\"主动出让 CPU\",\"执行信号量的 wait()操作\"]', '在等待键盘输入的操作中，当前线程处于阻塞态，键盘输入完成后，再调出相应的中断服务程序进行处理，由中断服务程序负责唤醒当前线程，选项 A 错误。当线程检测到缺页异常时，会调用缺页异常处理程序从外存调入缺失的页面，线程状态从运行态转换为阻塞态，选项 B 错误。当线程的时间片用完后，主动放弃 CPU，此时若线程还未执行完，就进入就绪队列等待下次调度，此时线程状态从运行态转换为就绪态，选项 C 正确。线程执行 wait() 后，若成功获取资源，则线程状态不变，若未能获取资源，则线程进入阻塞态，选项 D 错误。', 'C', 52, 0, NULL, 0, '2026-05-14 15:01:01.034', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2070, 105, '【2024统考真题】下列选项中，操作系统在终止进程时不一定执行的是（ ）。', 'single', '第二章', '[\"终止子进程\",\"回收进程占用的设备\",\"释放进程控制块\",\"回收为进程分配的内存\"]', '当操作系统终止进程时，所有的进程资源（如内存空间、进程控制块、设备、打开文件、I/O 缓冲区等）都会被释放。有些系统不允许子进程在父进程已经终止的情况下存在，对于这类系统，若一个进程终止，则它的所有子进程也终止，这种现象称为级联终止。但是，不是所有操作系统都是这么设计的，因此终止子进程不一定在终止进程时执行。', 'A', 53, 0, NULL, 0, '2026-05-14 15:01:01.034', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2071, 105, '【2024统考真题】若进程 P 中的线程 T 先打开文件，得到文件描述符 fd，再创建两个线程 Ta 和 Tb，则在下列资源中，Ta 与 Tb 可共享的是（ ）。\nI. 进程 P 的地址空间    II. 线程 T 的栈    III. 文件描述符 fd', 'single', '第二章', '[\"仅 I\",\"仅 I、III\",\"仅 II、III\",\"I、II、III\"]', '线程可理解为轻量级进程，仅拥有一点必不可少、能保证独立运行的资源。例如，在每个线程中都有一个用于控制线程运行的线程控制块（TCB）、用于指示被执行指令序列的程序计数器、保留局部变量、少数状态参数和返回地址等的一组寄存器和堆栈。因此，线程 T 的栈空间是线程 T 所独有的，不会被线程 Ta 和 Tb 共享。多个线程共享所属进程所拥有的资源，进程 P 的线程可以访问进程 P 的全部地址空间和资源（如已打开的文件、定时器、信号量机构等）以及它申请到的 I/O 设备等。综上所述，Ta 和 Tb 可共享的是进程 P 的地址空间和文件描述符 fd。', 'B', 54, 0, NULL, 0, '2026-05-14 15:01:01.036', '2026-05-14 15:02:12.629', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2072, 105, '01. 一个进程映像是（ ）。', 'single', '第二章', '[\"由协处理器执行的一个程序\",\"一个独立的程序 + 数据集\",\"PCB结构与程序和数据的组合\",\"一个独立的程序\"]', '进程映像是PCB、程序段和数据的组合，其中PCB是进程存在的唯一标志。', 'C', 1, 0, NULL, 0, '2026-05-14 15:09:15.381', '2026-05-14 15:09:15.381', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2073, 105, '02. 进程之间交换数据不能通过（ ）途径进行。', 'single', '第二章', '[\"共享文件\",\"消息传递\",\"访问进程地址空间\",\"访问共享存储区\"]', '每个进程包含独立的地址空间，进程各自的地址空间是私有的，只能执行自己地址空间中的程序，且只能访问自己地址空间中的数据，相互访问会导致指针的越界错误。因此，进程之间不能直接交换数据，但可利用操作系统提供的共享文件、消息传递、共享存储区等进行通信。', 'C', 2, 0, NULL, 0, '2026-05-14 15:09:15.382', '2026-05-14 15:09:15.382', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2074, 105, '03. 进程与程序的根本区别是（ ）。', 'single', '第二章', '[\"静态和动态特点\",\"是不是被调入内存\",\"是不是具有就绪、运行和等待三种状态\",\"是不是占有处理器\"]', '动态性是进程最重要的特性，以此来区分别为文件形式的静态程序。操作系统引入进程的概念，是为了从变化的角度动态地分析和研究程序的执行。', 'A', 3, 0, NULL, 0, '2026-05-14 15:09:15.383', '2026-05-14 15:09:15.383', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2075, 105, '04. 下列关于进程的描述中，最不符合操作系统对进程的理解的是（ ）。', 'single', '第二章', '[\"进程是在多程序环境中的完整程序\",\"进程可以由程序、数据和PCB描述\",\"线程（Thread）是一种特殊的进程\",\"进程是程序在一个数据集合上的运行过程，它是系统进行资源分配和调度的一个独立单元\"]', '进程是一个独立的运行单位，也是操作系统进行资源分配和调度的基本单位。它包括PCB、程序和数据以及执行栈区，仅仅说进程是在多程序环境下的完整程序是不合适的，因为程序是静态的，它以文件形式存放在计算机的硬盘内，而进程是动态的。', 'A', 4, 0, NULL, 0, '2026-05-14 15:09:15.383', '2026-05-14 15:09:15.383', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2076, 105, '05. 下列关于并发进程特性的叙述中，正确的是（ ）。', 'single', '第二章', '[\"进程是一个动态过程，其生命周期是连续的\",\"并发进程执行完毕后，一定能够得到相同的结果\",\"并发进程对共享变量的操作结果与执行速度无关\",\"并发进程的运行结果具有不可再现性\"]', '并发进程可能因等待资源或因被抢占 CPU 而暂停运行，其生命周期是不连续的。执行速度会影响进程间的执行顺序和内存冲突问题，从而导致每次运行可能得到不同的结果。并发进程之间存在相互竞争和制约，导致每次运行可能得到不同的结果。', 'D', 5, 0, NULL, 0, '2026-05-14 15:09:15.385', '2026-05-14 15:09:15.385', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2077, 105, '06. 下列关于进程的叙述中，正确的是（ ）。', 'single', '第二章', '[\"进程获得处理器运行是通过调度得到的\",\"优先级是进程调度的重要依据，一旦确定就不能改动\",\"在单处理器系统中，任何时刻都只有一个进程处于运行态\",\"进程申请处理器而得不到满足时，其状态变为阻塞态\"]', '选项 B 错在优先级分静态和动态两种，动态优先级是根据运行情况而随时调整的。选项 C 错在系统发生死锁时有可能进程全部都处于阻塞态，CPU 空闲。选项 D 错在进程申请处理器而得不到满足时就处于就绪态，等待处理器的调度。', 'A', 6, 0, NULL, 0, '2026-05-14 15:09:15.386', '2026-05-14 15:09:15.386', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2078, 105, '07. 并发进程执行的相对速度是（ ）。', 'single', '第二章', '[\"由进程的程序结构决定的\",\"由进程自己来控制的\",\"与进程调度策略有关\",\"在进程被创建时确定的\"]', '并发进程执行的相对速度与进程调度策略有关，因为进程调度策略决定了哪些进程可以获得处理器，以及获得处理器的时间长短，从而影响进程执行的速度和效率。', 'C', 7, 0, NULL, 0, '2026-05-14 15:09:15.387', '2026-05-14 15:09:15.387', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2079, 105, '08. 下列任务中，（ ）不是由进程创建原语完成的。', 'single', '第二章', '[\"申请 PCB 并初始化\",\"为进程分配内存空间\",\"为进程分配 CPU\",\"将进程插入就绪队列\"]', '进程创建原语的执行过程：申请空白 PCB，并为新进程唯一的数字标识符。为新进程分配资源，包括内存、I/O 等设备。初始化 PCB，将新进程插入就绪队列。从上述过程可以看出，为进程分配 CPU 不是由进程创建原语完成的，而是由进程调度实现的。', 'C', 8, 0, NULL, 0, '2026-05-14 15:09:15.388', '2026-05-14 15:09:15.388', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2080, 105, '09. 下列关于进程和程序的叙述中，错误的是（ ）。', 'single', '第二章', '[\"一个进程在其生命期中可执行多个程序\",\"一个进程在同一时刻可执行多个程序\",\"一个程序的多次运行可形成多个不同的进程\",\"一个程序的一次执行可产生多个进程\"]', '一个进程可以顺序地执行一个或多个程序，只要在执行过程中改变其 CPU 状态和内存空间即可，但不能同时执行多个程序，选项 B 错误。选项 A 正确。一个程序可以对应多个进程，即多个进程可执行同一个程序。例如，同一个文字编辑器可以被多个用户或多个窗口同时运行，每次运行都会形成一个新进程。一个程序在执行过程中也可产生多个进程，例如，一个程序可以通过系统调用 fork() 或 create() 来创建子进程，从而实现并发处理或分布式计算。选项 C 和 D 正确。', 'B', 9, 0, NULL, 0, '2026-05-14 15:09:15.389', '2026-05-14 15:09:15.389', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2081, 105, '10. 下列选项中，导致创建新进程的操作是（ ）。\nI. 用户登录\nII. 高级调度发生时\nIII. 操作系统响应用户提出的请求\nIV. 用户打开了一个浏览器程序', 'single', '第二章', '[\"仅 I 和 IV\",\"仅 II 和 IV\",\"I、II 和 IV\",\"全部\"]', '用户登录时，操作系统会为用户创建一个登录进程，用于验证用户身份和提供用户界面。高级调度即作业调度，会从后备队列上选择一个作业调入内存，并为之创建相应的进程。操作系统响应用户提出的请求时，通常都会为用户创建一个子进程，用于执行用户指定的任务或程序。用户打开一个浏览器程序时，也是一种操作系统响应用户请求的情况，同样会创建一个新进程。', 'D', 10, 0, NULL, 0, '2026-05-14 15:09:15.389', '2026-05-14 15:09:15.389', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2082, 105, '11. 操作系统是根据（ ）来对并发执行的进程进行控制和管理的。', 'single', '第二章', '[\"进程的基本状态\",\"进程控制块\",\"多道程序设计\",\"进程的优先权\"]', '在进程的整个生命周期中，系统总是通过其 PCB 对进程进行控制。也就是说，系统是根据进程的 PCB 而非任何其他因素来感知进程存在的。PCB 是进程存在的唯一标志。同时 PCB 常驻内存。A 和 D 选项的内容都包含在 PCB 中。', 'B', 11, 0, NULL, 0, '2026-05-14 15:09:15.391', '2026-05-14 15:09:15.391', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2083, 105, '12. 在任何时刻，一个进程的状态变化（ ）引起另一个进程的状态变化。', 'single', '第二章', '[\"必定\",\"一定不\",\"不一定\",\"不可能\"]', '一个进程的状态变化可能引起另一个进程的状态变化。例如，一个进程时间片用完，可能引起另一个就绪进程的运行。同时，一个进程的状态变化也可能不会引起其他进程的状态变化，例如，一个进程由阻塞态转换为就绪态就不会引起其他进程的状态变化。', 'C', 12, 0, NULL, 0, '2026-05-14 15:09:15.393', '2026-05-14 15:09:15.393', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2084, 105, '13. 在单处理器系统中，若同时存在 10 个进程，则处于就绪队列中的进程最多有（ ）个。', 'single', '第二章', '[\"1\",\"8\",\"9\",\"10\"]', '在单处理器系统中，不可能出现 10 个进程都处于就绪态的情况，但 9 个进程处于就绪态、1 个进程处于运行态是可能的。此外还要想到，可能 10 个进程都处于阻塞态。', 'C', 13, 0, NULL, 0, '2026-05-14 15:09:15.395', '2026-05-14 15:09:15.395', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2085, 105, '14. 一个进程释放了一台打印机，它可能改变（ ）的状态。', 'single', '第二章', '[\"自身进程\",\"输入/输出进程\",\"另一个等待打印机的进程\",\"所有等待打印机的进程\"]', '由于打印机是独占资源，当一个进程释放打印机后，另一个等待打印的进程就可能从阻塞态转为就绪态。当然，也存在一个进程执行完毕后由运行态转换为终止态并释放打印机的情况，但这并不是由于释放打印机引起的，相反是因为运行完成才释放了打印机。', 'C', 14, 0, NULL, 0, '2026-05-14 15:09:15.396', '2026-05-14 15:09:15.396', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2086, 105, '15. 系统进程所请求的一次 I/O 操作完成后，将使进程状态从（ ）。', 'single', '第二章', '[\"运行态变为就绪态\",\"运行态变为阻塞态\",\"就绪态变为运行态\",\"阻塞态变为就绪态\"]', 'I/O 操作完成前进程在等待结果，状态为阻塞态；完成后进程等待事件就绪，变为就绪态。', 'D', 15, 0, NULL, 0, '2026-05-14 15:09:15.397', '2026-05-14 15:09:15.397', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2087, 105, '16. 一个进程的基本状态可以从其他两种基本状态转变过去，这个基本的状态一定是（ ）。', 'single', '第二章', '[\"运行态\",\"阻塞态\",\"就绪态\",\"终止态\"]', '只有就绪态可以既由运行态转变过去又能由阻塞态转变过去。时间片到时，运行态变为就绪态；当所需要资源到达时，进程由阻塞态转换为就绪态。', 'C', 16, 0, NULL, 0, '2026-05-14 15:09:15.398', '2026-05-14 15:09:15.398', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2088, 105, '17. 在分时系统中，通常处于（ ）的进程最多。', 'single', '第二章', '[\"运行态\",\"就绪态\",\"阻塞态\",\"终止态\"]', '分时系统中处于就绪态的进程最多，这些进程都在争夺 CPU 的使用权，而 CPU 的数量是有限的。处于运行态的进程只能有一个或少数几个。处于阻塞态的进程也不会太多，阻塞事件的发生频率不会太高。处于终止态的进程也不多，这些进程已释放资源，不再占用内存空间。', 'B', 17, 0, NULL, 0, '2026-05-14 15:09:15.399', '2026-05-14 15:09:15.399', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2089, 105, '18. 并发进程失去封闭性，是指（ ）。', 'single', '第二章', '[\"多个相对独立的进程以各自的速度向前推进\",\"并发进程的执行结果与速度无关\",\"并发进程执行时，在不同时刻发生的错误\",\"并发进程共享变量，其执行结果与速度有关\"]', '程序封闭性是指进程执行的结果只取决于进程本身，不受外界影响。也就是说，进程在执行过程中不管是不停顿地执行，还是走走停停，进程的执行速度都不会改变其执行结果。失去封闭性后，不同速度下的执行结果可能不同。', 'D', 18, 0, NULL, 0, '2026-05-14 15:09:15.399', '2026-05-14 15:09:15.399', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2090, 105, '19. 通常用户进程被建立后，（ ）。', 'single', '第二章', '[\"便一直存在于系统中，直到被操作人员撤销\",\"随着进程运行的正常或不正常结束而撤销\",\"随着时间片轮转而撤销与建立\",\"随着进程的阻塞或者唤醒而撤销与建立\"]', '进程有它的生命周期，不会一直存在于系统中，也不一定需要用户显式地撤销。进程在时间片结束时只是就绪，而不是撤销。阻塞和唤醒是进程生存期的中间状态。进程可在完成时撤销，或在出现内存错误等时撤销。', 'B', 19, 0, NULL, 0, '2026-05-14 15:09:15.400', '2026-05-14 15:09:15.400', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2091, 105, '20. 进程在处理器上执行时，（ ）。', 'single', '第二章', '[\"进程之间是无关的，具有封闭特性\",\"进程之间都有交互性，相互依赖、相互制约，具有并发性\",\"具有并发性，即同时执行的特性\",\"进程之间可能是无关的，但也可能是有交互性的\"]', '选项 A 和 B 说得都太绝对，进程之间可能具有相关性，也可能是相互独立的。选项 C 错在“同时”。', 'D', 20, 0, NULL, 0, '2026-05-14 15:09:15.405', '2026-05-14 15:09:15.405', NULL, NULL, NULL);
INSERT INTO `question_item` VALUES (2092, 105, '【2025统考真题】某系统中进程的虚拟地址空间包括内核区、用户栈、运行时堆、可读/写数据段、只读代码段等区域，其布局如下图所示，图中阴影部分表示未占用区域。现有C语言程序的部分代码如下。\n\n![image](https://q-bigo.oss-cn-shenzhen.aliyuncs.com/bigo/questions/2026/05/14/2-6a481e2a-2e50-41ca-8f00-ce1d272afab7.png)', 'open', '第二章', '[]', '', '见小问解析。', 0, 0, NULL, 0, '2026-05-14 16:08:30.378', '2026-05-14 16:08:30.378', NULL, '[{\"id\":\"sub-1778745846852-1\",\"title\":\"上述程序执行时，其进程控制块位于哪个区域？执行scanf()等待键盘输入时，该进程处于什么状态？\",\"answer\":\"进程控制块（PCB）是操作系统内核用于管理进程的核心数据结构，始终位于内核区。\\n当进程执行scanfO等待键盘输入时，因需等待I/O完成而主动放弃CPU，进入阻塞态。\",\"analysis\":\"\"},{\"id\":\"sub-1778745944768-2\",\"title\":\"main()函数的代码位于哪个区域？其直接调用的哪些函数的功能需通过执行驱动程序实现？\",\"answer\":\"main()函数的代码存储在只读代码段中。scanfO和printfO虽为标准库函数，但其底层通过\\n系统调用访问设备（如键盘、终端），最终依赖设备驱动程序完成实际I/O操作。\",\"analysis\":\"\"},{\"id\":\"sub-1778745971809-3\",\"title\":\"变量ptr被分配在哪个区域？若变量length未被分配在寄存器中，则会被分配在哪个区域？ptr指向的字符串位于哪个区域？\",\"answer\":\"ptr是全局变量，被分配在可读/写数据段；length是main()中的局部变量，若未被优化至\\n寄存器，则分配在用户栈；ptr指向的字符串由malloc()动态分配，位于运行时堆中。\",\"analysis\":\"\"}]', NULL);
INSERT INTO `question_item` VALUES (2093, 106, '操作系统是对（ ）进行管理的软件。', 'single', '第一章', '[\"软件\",\"硬件\",\"计算机资源\",\"应用程序\"]', '操作系统管理计算机的硬件和软件资源，这些资源统称为计算机资源。注意，操作系统不仅管理处理机、存储器等硬件资源，还管理文件，文件不属于硬件资源，但属于计算机资源。', 'C', 1, 0, NULL, 0, '2026-05-18 18:02:54.294', '2026-05-18 22:13:04.487', NULL, '', '**结论：**  \n操作系统是对**计算机资源**进行管理的软件。  \n\n**推理步骤：**  \n1. 操作系统的核心功能是管理计算机系统中**所有资源**，包括硬件（如CPU、内存）和软件（如文件、程序）。  \n2. 硬件只是资源的一部分，软件资源（如数据、程序）同样由操作系统调度和管理。  \n3. 选项中“计算机资源”涵盖硬件和软件，表述最全面准确。  \n\n**易错点：**  \n- 误选B（硬件）：操作系统确实管理硬件，但**遗漏软件资源**（如文件系统），属于以偏概全。  \n- 误选A（软件）或D（应用程序）：两者仅涉及软件的部分内容，且应用程序属于用户层，操作系统不直接管理其内部逻辑。');
INSERT INTO `question_item` VALUES (2094, 106, '下面的（ ）资源不是操作系统应该管理的。', 'single', '第一章', '[\"PU\",\"内存\",\"外存\",\"源程序\"]', '操作系统负责管理计算机系统的硬件和软件资源，包括 CPU、内存、外存等，以提供高效、安全、抽象的运行环境。源程序虽以文件形式存储在外存中，但其具体内容（如代码语义、编程逻辑）并不属于操作系统管理的范畴。操作系统对文件的管理关注的是文件的逻辑组织、存储分配、访问控制及元数据（如文件名、大小、权限、创建时间等），而非文件内容的语义。因此，源程序作为具有特定语义的用户数据，其内容本身并非操作系统的管理对象。', 'D', 2, 0, NULL, 0, '2026-05-18 18:02:54.297', '2026-05-18 18:02:54.297', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2095, 106, '下列选项中，（ ）不是操作系统关心的问题。', 'single', '第一章', '[\"管理计算机裸机\",\"设计、提供用户程序与硬件系统的界面\",\"管理计算机系统资源\",\"高级程序设计语言的编译器\"]', '操作系统管理计算机软/硬件资源，扩充裸机以提供功能更强大的扩充机器，并充当用户与硬件交互的中介。高级程序设计语言的编译器显然不是操作系统关心的问题。编译器的实质是一段程序指令，它存储在计算机中，是上述水杯中的水。', 'D', 3, 0, NULL, 0, '2026-05-18 18:02:54.298', '2026-05-18 18:02:54.298', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2096, 106, '操作系统的基本功能是（ ）。', 'single', '第一章', '[\"提供功能强大的网络管理工具\",\"提供用户界面方便用户使用\",\"提供方便的可视化编辑程序\",\"控制和管理系统内的各种资源\"]', '操作系统是指控制和管理整个计算机系统的硬件和软件资源，合理地组织、调度计算机的工作和资源的分配，以便为用户和其他软件提供方便的接口与环境的程序集合。选项 A、B、C 都可理解成应用程序为用户提供的服务，是应用程序的功能，而不是操作系统的功能。', 'D', 4, 0, NULL, 0, '2026-05-18 18:02:54.299', '2026-05-18 18:02:54.299', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2097, 106, '下列关于并发性的叙述中，正确的是（ ）。', 'single', '第一章', '[\"并发性是指若干事件在同一时刻发生\",\"并发性是指若干事件在不同时刻发生\",\"并发性是指若干事件在同一时间间隔内发生\",\"并发性是指若干事件在不同时间间隔内发生\"]', '并发性是指若干事件在同一时间间隔内发生，而并行性是指若干事件在同一时刻发生。', 'C', 5, 0, NULL, 0, '2026-05-18 18:02:54.299', '2026-05-18 18:02:54.299', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2098, 106, '系统调用是由操作系统提供给用户的，它（ ）。', 'single', '第一章', '[\"直接通过键盘交互方式使用\",\"只能通过用户程序间接使用\",\"是命令接口中的命令\",\"与系统的命令一样\"]', '系统调用是操作系统为应用程序使用内核功能所提供的接口。', 'B', 6, 0, NULL, 0, '2026-05-18 18:02:54.300', '2026-05-18 18:02:54.300', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2099, 106, '操作系统提供给编程人员的接口是（ ）。', 'single', '第一章', '[\"库函数\",\"高级语言\",\"系统调用\",\"子程序\"]', '操作系统为编程人员提供的接口是程序接口，即系统调用。', 'C', 7, 0, NULL, 0, '2026-05-18 18:02:54.300', '2026-05-18 18:02:54.300', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2100, 106, '系统调用的目的是（ ）。', 'single', '第一章', '[\"请求系统服务\",\"中止系统服务\",\"申请系统资源\",\"释放系统资源\"]', '操作系统不允许用户直接操作各种硬件资源，因此用户程序只能通过系统调用的方式来请求内核为其服务，间接地使用各种资源。', 'A', 8, 0, NULL, 0, '2026-05-18 18:02:54.301', '2026-05-18 18:02:54.301', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2101, 106, '下列关于操作系统的叙述中，错误的是（ ）。', 'single', '第一章', '[\"操作系统是管理资源的程序\",\"操作系统是管理用户程序执行的程序\",\"操作系统是能使系统资源提高效率的程序\",\"操作系统是用来编程的程序\"]', '操作系统是用来管理资源的程序，用户程序也是在操作系统的管理下完成的。配置了操作系统的机器与裸机相比，资源利用率大大提高。操作系统不能直接用来编程，选项 D 错误。', 'D', 9, 0, NULL, 0, '2026-05-18 18:02:54.302', '2026-05-18 18:02:54.302', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2102, 106, '下列关于库函数和系统调用的区别与联系的说法中，错误的是（ ）。', 'single', '第一章', '[\"系统调用用于请求内核服务，部分库函数通过系统调用实现功能\",\"系统调用需要陷入内核态执行，而普通库函数（如字符串处理）通常在用户态执行\",\"所有库函数的实现都依赖系统调用，没有系统调用则无法完成任何功能\",\"库函数具有良好的可移植性，可跨平台使用；系统调用则与具体操作系统紧密耦合\"]', '并非所有库函数都依赖系统调用。例如，字符串处理、数学计算等纯用户态操作完全在用户空间中完成，无须陷入内核；只有涉及 I/O、进程控制等资源访问的库函数才会调用系统调用。', 'C', 10, 0, NULL, 0, '2026-05-18 18:02:54.303', '2026-05-18 18:02:54.303', NULL, '', NULL);
INSERT INTO `question_item` VALUES (2103, 106, '【2010统考真题】下列选项中，操作系统提供给应用程序的接口是（ ）。', 'single', '第一章', '[\"系统调用\",\"中断\",\"库函数\",\"原语\"]', '操作系统接口主要有命令接口和程序接口（也称系统调用）。库函数是高级语言中提供的与系统调用对应的函数（也有些库函数与系统调用无关），目的是隐藏“访管”指令的细节，使系统调用更为方便、抽象。但是，库函数属于用户程序而非系统调用，是系统调用的上层。', 'A', 11, 0, NULL, 0, '2026-05-18 18:02:54.304', '2026-05-18 18:02:54.304', NULL, '', NULL);

-- ----------------------------
-- Table structure for sys_permission
-- ----------------------------
DROP TABLE IF EXISTS `sys_permission`;
CREATE TABLE `sys_permission`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `permission_code` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `permission_name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `permission_desc` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_sys_permission_permission_code`(`permission_code` ASC) USING BTREE,
  INDEX `idx_sys_permission_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 5 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_permission
-- ----------------------------
INSERT INTO `sys_permission` VALUES (1, 'BANK_READ', '题库读取', '查看题库与题目数据', 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_permission` VALUES (2, 'BANK_WRITE', '题库写入', '创建/编辑/删除题库和题目', 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_permission` VALUES (3, 'QUESTION_IMPORT', '题库导入', '文档批量导题权限', 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_permission` VALUES (4, 'ADMIN_DASHBOARD', '管理后台', '访问管理端仪表盘权限', 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);

-- ----------------------------
-- Table structure for sys_role
-- ----------------------------
DROP TABLE IF EXISTS `sys_role`;
CREATE TABLE `sys_role`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `role_code` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `role_name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `role_desc` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `enabled` tinyint(1) NOT NULL DEFAULT 1,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_sys_role_role_code`(`role_code` ASC) USING BTREE,
  INDEX `idx_sys_role_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role
-- ----------------------------
INSERT INTO `sys_role` VALUES (1, 'R_USER', '普通用户', '移动端/用户端学习权限', 1, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role` VALUES (2, 'R_ADMIN', '管理员', '后台运营与题库管理权限', 1, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role` VALUES (3, 'R_SUPER', '超级管理员', '系统全量管理权限', 1, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);

-- ----------------------------
-- Table structure for sys_role_permission
-- ----------------------------
DROP TABLE IF EXISTS `sys_role_permission`;
CREATE TABLE `sys_role_permission`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `role_id` bigint NOT NULL,
  `permission_id` bigint NOT NULL,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_sys_role_permission`(`role_id` ASC, `permission_id` ASC) USING BTREE,
  INDEX `idx_sys_role_permission_role_id`(`role_id` ASC) USING BTREE,
  INDEX `idx_sys_role_permission_permission_id`(`permission_id` ASC) USING BTREE,
  INDEX `idx_sys_role_permission_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 12 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role_permission
-- ----------------------------
INSERT INTO `sys_role_permission` VALUES (1, 1, 1, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (2, 1, 2, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (3, 1, 3, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (4, 2, 1, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (5, 2, 2, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (6, 2, 3, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (7, 2, 4, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (8, 3, 1, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (9, 3, 2, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (10, 3, 3, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_role_permission` VALUES (11, 3, 4, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);

-- ----------------------------
-- Table structure for sys_user_role
-- ----------------------------
DROP TABLE IF EXISTS `sys_user_role`;
CREATE TABLE `sys_user_role`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `role_id` bigint NOT NULL,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_sys_user_role`(`user_id` ASC, `role_id` ASC) USING BTREE,
  INDEX `idx_sys_user_role_user_id`(`user_id` ASC) USING BTREE,
  INDEX `idx_sys_user_role_role_id`(`role_id` ASC) USING BTREE,
  INDEX `idx_sys_user_role_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 5 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_user_role
-- ----------------------------
INSERT INTO `sys_user_role` VALUES (1, 1, 1, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_user_role` VALUES (2, 2, 2, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_user_role` VALUES (3, 3, 3, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `sys_user_role` VALUES (4, 3, 2, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);

-- ----------------------------
-- Table structure for user_account
-- ----------------------------
DROP TABLE IF EXISTS `user_account`;
CREATE TABLE `user_account`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `account` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `password` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `nickname` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `avatar_url` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `level_num` bigint NOT NULL DEFAULT 1,
  `study_days` bigint NOT NULL DEFAULT 0,
  `points` bigint NOT NULL DEFAULT 0,
  `title` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `total_questions` bigint NOT NULL DEFAULT 0,
  `accuracy_rate` decimal(5, 2) NOT NULL DEFAULT 0.00,
  `weekly_growth` bigint NOT NULL DEFAULT 0,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_user_account_account`(`account` ASC) USING BTREE,
  INDEX `idx_user_account_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of user_account
-- ----------------------------
INSERT INTO `user_account` VALUES (1, 'user@example.com', '123456', '李华', 'https://images.unsplash.com/photo-1535713875002-d1d0cf377fde', 3, 14, 420, '稳步进阶', 128, 81.25, 18, 0, '2026-03-28 19:45:30.000', '2026-04-03 16:24:20.000', NULL);
INSERT INTO `user_account` VALUES (2, 'admin', '123456', '系统管理员', 'https://images.unsplash.com/photo-1568602471122-7832951cc4c5', 10, 365, 9999, '运营专家', 0, 100.00, 100, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);
INSERT INTO `user_account` VALUES (3, 'root', '123456', '超级管理员', 'https://images.unsplash.com/photo-1500648767791-00dcc994a43e', 20, 730, 20000, '系统掌舵者', 0, 100.00, 100, 0, '2026-04-03 17:08:24.000', '2026-04-03 17:08:24.000', NULL);

-- ----------------------------
-- Table structure for user_badge
-- ----------------------------
DROP TABLE IF EXISTS `user_badge`;
CREATE TABLE `user_badge`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `icon` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `name` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `color` varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `display_order` bigint NOT NULL DEFAULT 0,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_user_badge_user_id`(`user_id` ASC) USING BTREE,
  INDEX `idx_user_badge_deleted_at`(`deleted_at` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of user_badge
-- ----------------------------
INSERT INTO `user_badge` VALUES (1, 1, 'military_tech', '学习坚持者', '#72FE88', 1, 0, '2026-03-28 19:45:30.000', '2026-03-30 16:07:50.000', NULL);
INSERT INTO `user_badge` VALUES (2, 1, 'auto_awesome', '解析达人', '#FFDCBF', 2, 0, '2026-03-28 19:45:30.000', '2026-03-28 19:45:30.000', NULL);
INSERT INTO `user_badge` VALUES (3, 1, 'local_fire_department', '周目标达成', '#FFFFFF', 3, 0, '2026-03-28 19:45:30.000', '2026-03-30 16:07:50.000', NULL);

-- ----------------------------
-- Table structure for user_study_daily
-- ----------------------------
DROP TABLE IF EXISTS `user_study_daily`;
CREATE TABLE `user_study_daily`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `study_date` date NOT NULL,
  `defeat_rate` decimal(5, 2) NOT NULL DEFAULT 0.00,
  `questions_count` bigint NOT NULL DEFAULT 0,
  `study_hours` decimal(8, 2) NOT NULL DEFAULT 0.00,
  `deleted` tinyint(1) NOT NULL DEFAULT 0,
  `created_at` datetime(3) NOT NULL,
  `updated_at` datetime(3) NOT NULL,
  `deleted_at` datetime(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `uk_user_study_date`(`user_id` ASC, `study_date` ASC) USING BTREE,
  INDEX `idx_user_study_daily_deleted_at`(`deleted_at` ASC) USING BTREE,
  INDEX `idx_user_study_daily_user_id`(`user_id` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 50 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of user_study_daily
-- ----------------------------
INSERT INTO `user_study_daily` VALUES (1, 1, '2026-03-28', 83.33, 6, 2.10, 0, '2026-03-28 19:45:30.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `user_study_daily` VALUES (2, 1, '2026-03-27', 96.10, 92, 1.80, 0, '2026-03-28 19:45:30.000', '2026-03-28 19:45:30.000', NULL);
INSERT INTO `user_study_daily` VALUES (3, 1, '2026-03-30', 37.50, 8, 1.64, 0, '2026-03-30 12:13:03.000', '2026-03-30 20:56:07.000', NULL);
INSERT INTO `user_study_daily` VALUES (4, 1, '2026-03-29', 66.67, 3, 1.20, 0, '2026-03-30 18:51:19.000', '2026-03-30 18:51:19.000', NULL);
INSERT INTO `user_study_daily` VALUES (28, 1, '2026-04-03', 75.00, 4, 1.60, 0, '2026-04-03 16:24:20.000', '2026-04-03 16:24:20.000', NULL);
INSERT INTO `user_study_daily` VALUES (29, 1, '2026-04-02', 66.67, 3, 1.20, 0, '2026-04-03 16:24:20.000', '2026-04-03 16:24:20.000', NULL);
INSERT INTO `user_study_daily` VALUES (30, 1, '2026-04-01', 83.33, 6, 2.10, 0, '2026-04-03 16:24:20.000', '2026-04-03 16:24:20.000', NULL);

SET FOREIGN_KEY_CHECKS = 1;
