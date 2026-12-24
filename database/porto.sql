/*
 Navicat Premium Data Transfer

 Source Server         : x
 Source Server Type    : MySQL
 Source Server Version : 80046
 Source Host           : localhost:3306
 Source Schema         : porto

 Target Server Type    : MySQL
 Target Server Version : 80046
 File Encoding         : 65001

 Date: 23/12/2026 21:25:39
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for api_logs
-- ----------------------------
DROP TABLE IF EXISTS `api_logs`;
CREATE TABLE `api_logs`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `id_client` bigint UNSIGNED NULL DEFAULT NULL,
  `id_client_key` bigint UNSIGNED NULL DEFAULT NULL,
  `id_user` bigint UNSIGNED NULL DEFAULT NULL,
  `http_method` varchar(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `endpoint` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `ip` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `forwarded_for` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `user_agent` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `origin` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `referer` varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `request_headers` json NULL,
  `request_body` json NULL,
  `response_headers` json NULL,
  `response_body` json NULL,
  `status_code` int UNSIGNED NOT NULL,
  `duration_ms` int UNSIGNED NOT NULL DEFAULT 0,
  `created_date` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 54 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of api_logs
-- ----------------------------

-- ----------------------------
-- Table structure for api_refresh_token
-- ----------------------------
DROP TABLE IF EXISTS `api_refresh_token`;
CREATE TABLE `api_refresh_token`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `id_client` bigint NULL DEFAULT NULL,
  `id_client_key` bigint NULL DEFAULT NULL,
  `id_user` bigint NULL DEFAULT NULL,
  `refresh_token` text CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL,
  `is_revoked` int NULL DEFAULT NULL,
  `expired_date` datetime NULL DEFAULT NULL,
  `revoked_date` datetime NULL DEFAULT NULL,
  `revoked_reason` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `create_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  INDEX `idx_id_client`(`id_client` ASC) USING BTREE,
  INDEX `idx_id_client_key`(`id_client_key` ASC) USING BTREE,
  INDEX `idx_is_revoked`(`is_revoked` ASC) USING BTREE,
  INDEX `idx_revoked_date`(`revoked_date` ASC) USING BTREE,
  INDEX `idx_expired_date`(`expired_date` ASC) USING BTREE,
  INDEX `idx_id_user`(`id_user` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 12 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of api_refresh_token
-- ----------------------------

-- ----------------------------
-- Table structure for client
-- ----------------------------
DROP TABLE IF EXISTS `client`;
CREATE TABLE `client`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `client_code` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `client_name` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `id_level` bigint NULL DEFAULT NULL,
  `client_type` varchar(2) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT 'P/C',
  `npwp` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT 'wajib jika client_type = C',
  `ktp` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT 'wajib jika client_type = P',
  `client_secret` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `access_token_exp` int NULL DEFAULT NULL,
  `refresh_token_exp` int NULL DEFAULT NULL,
  `logo` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT 0 COMMENT '1/0',
  `create_user` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  UNIQUE INDEX `idx_client_code`(`client_code` ASC) USING BTREE,
  INDEX `idx_client_type`(`client_type` ASC) USING BTREE,
  INDEX `idx_npwp`(`npwp` ASC) USING BTREE,
  INDEX `idx_ktp`(`ktp` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE,
  INDEX `idx_id_level`(`id_level` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of client
-- ----------------------------
INSERT INTO `client` VALUES (1, 'ADM000', 'Administrator', 5, 'P', NULL, NULL, 'ADM0001', 900, 604800, NULL, 1, 'administrator', '2026-12-14 19:45:05', NULL, NULL);

-- ----------------------------
-- Table structure for client_ip_whitelist
-- ----------------------------
DROP TABLE IF EXISTS `client_ip_whitelist`;
CREATE TABLE `client_ip_whitelist`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `id_client` bigint NULL DEFAULT NULL,
  `ip_whitelist` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT 0,
  `create_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  INDEX `idx_id_client`(`id_client` ASC) USING BTREE,
  INDEX `idx_ip_whitelist`(`ip_whitelist` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of client_ip_whitelist
-- ----------------------------
INSERT INTO `client_ip_whitelist` VALUES (1, 1, '127.0.0.1', 1, 'administrator', '2026-12-14 19:47:50', NULL, NULL);

-- ----------------------------
-- Table structure for client_key
-- ----------------------------
DROP TABLE IF EXISTS `client_key`;
CREATE TABLE `client_key`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `id_client` bigint NULL DEFAULT NULL,
  `kid` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `channel_id` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT 'gabungan dari 3 huruf di client_code, id_client, id_key',
  `key_file` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL COMMENT 'nama file public key .pem client',
  `is_auto_refresh_token` int NULL DEFAULT NULL,
  `is_refresh` int NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT 0,
  `create_user` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  UNIQUE INDEX `idx_kid`(`kid` ASC) USING BTREE,
  UNIQUE INDEX `idx_channel_id`(`channel_id` ASC) USING BTREE,
  INDEX `idx_id_client`(`id_client` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE,
  INDEX `idx_is_auto_refresh_token`(`is_auto_refresh_token` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of client_key
-- ----------------------------
INSERT INTO `client_key` VALUES (1, 1, 'KEY-ADM000', 'ADM11', 'x_public_key.pem', 1, 1, 1, 'administrator', '2026-12-14 19:46:41', NULL, NULL);

-- ----------------------------
-- Table structure for client_level
-- ----------------------------
DROP TABLE IF EXISTS `client_level`;
CREATE TABLE `client_level`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `level_code` varchar(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `level_name` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `description` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT NULL COMMENT '1/0',
  `create_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  UNIQUE INDEX `idx_level_code`(`level_code` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 5 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of client_level
-- ----------------------------
INSERT INTO `client_level` VALUES (1, 'BRZ', 'BRONZE', 'Level Bronze', 1, 'administrator', '2026-12-14 19:40:11', NULL, NULL);
INSERT INTO `client_level` VALUES (2, 'SVR', 'SILVER', 'Level Silver', 1, 'administrator', '2026-12-14 19:40:11', NULL, NULL);
INSERT INTO `client_level` VALUES (3, 'GLD', 'GOLD', 'Level Gold', 1, 'administrator', '2026-12-14 19:40:11', NULL, NULL);
INSERT INTO `client_level` VALUES (4, 'PLT', 'PLATINUM', 'Level Platinum', 1, 'administrator', '2026-12-14 19:40:11', NULL, NULL);
INSERT INTO `client_level` VALUES (5, 'ADM', 'ADMINISTRATOR', 'Level Administrator', 1, 'administrator', '2026-12-14 19:40:11', NULL, NULL);

-- ----------------------------
-- Table structure for master_province
-- ----------------------------
DROP TABLE IF EXISTS `master_province`;
CREATE TABLE `master_province`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `code` varchar(5) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `name` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT 1,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `x_id`(`id` ASC) USING BTREE,
  INDEX `x_code`(`code` ASC) USING BTREE,
  INDEX `x_is_active`(`is_active` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 37 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of master_province
-- ----------------------------
INSERT INTO `master_province` VALUES (37, '11', 'ACEH', 1);
INSERT INTO `master_province` VALUES (38, '12', 'SUMATERA UTARA', 1);
INSERT INTO `master_province` VALUES (39, '13', 'SUMATERA BARAT', 1);
INSERT INTO `master_province` VALUES (40, '14', 'RIAU', 1);
INSERT INTO `master_province` VALUES (41, '15', 'JAMBI', 1);
INSERT INTO `master_province` VALUES (42, '16', 'SUMATERA SELATAN', 1);
INSERT INTO `master_province` VALUES (43, '17', 'BENGKULU', 1);
INSERT INTO `master_province` VALUES (44, '18', 'LAMPUNG', 1);
INSERT INTO `master_province` VALUES (45, '19', 'KEPULAUAN BANGKA BELITUNG', 1);
INSERT INTO `master_province` VALUES (46, '21', 'KEPULAUAN RIAU', 1);
INSERT INTO `master_province` VALUES (47, '31', 'DKI JAKARTA', 1);
INSERT INTO `master_province` VALUES (48, '32', 'JAWA BARAT', 1);
INSERT INTO `master_province` VALUES (49, '33', 'JAWA TENGAH', 1);
INSERT INTO `master_province` VALUES (50, '34', 'DAERAH ISTIMEWA YOGYAKARTA', 1);
INSERT INTO `master_province` VALUES (51, '35', 'JAWA TIMUR', 1);
INSERT INTO `master_province` VALUES (52, '36', 'BANTEN', 1);
INSERT INTO `master_province` VALUES (53, '51', 'BALI', 1);
INSERT INTO `master_province` VALUES (54, '52', 'NUSA TENGGARA BARAT', 1);
INSERT INTO `master_province` VALUES (55, '53', 'NUSA TENGGARA TIMUR', 1);
INSERT INTO `master_province` VALUES (56, '61', 'KALIMANTAN BARAT', 1);
INSERT INTO `master_province` VALUES (57, '62', 'KALIMANTAN TENGAH', 1);
INSERT INTO `master_province` VALUES (58, '63', 'KALIMANTAN SELATAN', 1);
INSERT INTO `master_province` VALUES (59, '64', 'KALIMANTAN TIMUR', 1);
INSERT INTO `master_province` VALUES (60, '65', 'KALIMANTAN UTARA', 1);
INSERT INTO `master_province` VALUES (61, '71', 'SULAWESI UTARA', 1);
INSERT INTO `master_province` VALUES (62, '72', 'SULAWESI TENGAH', 1);
INSERT INTO `master_province` VALUES (63, '73', 'SULAWESI SELATAN', 1);
INSERT INTO `master_province` VALUES (64, '74', 'SULAWESI TENGGARA', 1);
INSERT INTO `master_province` VALUES (65, '75', 'GORONTALO', 1);
INSERT INTO `master_province` VALUES (66, '76', 'SULAWESI BARAT', 1);
INSERT INTO `master_province` VALUES (67, '81', 'MALUKU', 1);
INSERT INTO `master_province` VALUES (68, '82', 'MALUKU UTARA', 1);
INSERT INTO `master_province` VALUES (69, '91', 'PAPUA', 1);
INSERT INTO `master_province` VALUES (70, '92', 'PAPUA BARAT', 1);
INSERT INTO `master_province` VALUES (71, '93', 'PAPUA SELATAN', 1);
INSERT INTO `master_province` VALUES (72, '94', 'PAPUA TENGAH', 1);
INSERT INTO `master_province` VALUES (73, '95', 'PAPUA PEGUNUNGAN', 1);

-- ----------------------------
-- Table structure for permission
-- ----------------------------
DROP TABLE IF EXISTS `permission`;
CREATE TABLE `permission`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `permission_code` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `permission_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `endpoint` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `description` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT 0 COMMENT '1/0',
  `create_user` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  UNIQUE INDEX `idx_permission_code`(`permission_code` ASC) USING BTREE,
  INDEX `idx_endpoint`(`endpoint` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of permission
-- ----------------------------

-- ----------------------------
-- Table structure for permission_level
-- ----------------------------
DROP TABLE IF EXISTS `permission_level`;
CREATE TABLE `permission_level`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `id_permission` bigint NULL DEFAULT NULL,
  `id_level` bigint NULL DEFAULT NULL,
  `can_read` int NULL DEFAULT NULL,
  `can_create` int NULL DEFAULT NULL,
  `can_update` int NULL DEFAULT NULL,
  `can_delete` int NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT 0,
  `create_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  INDEX `idx_id_permission`(`id_permission` ASC) USING BTREE,
  INDEX `idx_id_level`(`id_level` ASC) USING BTREE,
  INDEX `idx_can_read`(`can_read` ASC) USING BTREE,
  INDEX `idx_can_create`(`can_create` ASC) USING BTREE,
  INDEX `idx_can_update`(`can_update` ASC) USING BTREE,
  INDEX `idx_can_delete`(`can_delete` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of permission_level
-- ----------------------------

-- ----------------------------
-- Table structure for permission_role
-- ----------------------------
DROP TABLE IF EXISTS `permission_role`;
CREATE TABLE `permission_role`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `id_permission` bigint NULL DEFAULT NULL,
  `id_role` bigint NULL DEFAULT NULL,
  `can_read` int NULL DEFAULT NULL,
  `can_create` int NULL DEFAULT NULL,
  `can_update` int NULL DEFAULT NULL,
  `can_delete` int NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT 0,
  `create_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  INDEX `idx_id_permission`(`id_permission` ASC) USING BTREE,
  INDEX `idx_id_role`(`id_role` ASC) USING BTREE,
  INDEX `idx_can_read`(`can_read` ASC) USING BTREE,
  INDEX `idx_can_create`(`can_create` ASC) USING BTREE,
  INDEX `idx_can_update`(`can_update` ASC) USING BTREE,
  INDEX `idx_can_delete`(`can_delete` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of permission_role
-- ----------------------------

-- ----------------------------
-- Table structure for role
-- ----------------------------
DROP TABLE IF EXISTS `role`;
CREATE TABLE `role`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `id_client` bigint NULL DEFAULT NULL,
  `role_code` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `role_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT NULL,
  `create_user` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  UNIQUE INDEX `idx_role_code`(`role_code` ASC) USING BTREE,
  INDEX `idx_id_client`(`id_client` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of role
-- ----------------------------
INSERT INTO `role` VALUES (1, 1, 'ADM', 'Administrator', 1, 'administrator', '2026-12-14 19:47:25', NULL, NULL);
INSERT INTO `role` VALUES (2, 1, 'AMN', 'Admin', 1, 'administrator', '2026-12-23 14:08:36', NULL, NULL);

-- ----------------------------
-- Table structure for user
-- ----------------------------
DROP TABLE IF EXISTS `user`;
CREATE TABLE `user`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `username` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `id_client` bigint NULL DEFAULT NULL,
  `last_login_date` datetime NULL DEFAULT NULL,
  `expired_at` date NULL DEFAULT NULL,
  `login_attemp` int NULL DEFAULT NULL,
  `is_locked` int NULL DEFAULT 0,
  `is_active` int NULL DEFAULT 0,
  `create_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  UNIQUE INDEX `idx_username`(`username` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE,
  INDEX `idx_id_client`(`id_client` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of user
-- ----------------------------
INSERT INTO `user` VALUES (1, 'administrator', '$2a$10$fIsbRv4adAhWobAQUdpMT./sPjsRNoqPFcOSCOQfR9Wdc.7H8IDwy', 1, '2026-12-23 20:35:05', '2046-12-14', 0, 0, 1, 'administrator', '2026-12-14 19:51:22', 'administrator', '2026-12-23 20:35:05');

-- ----------------------------
-- Table structure for user_role
-- ----------------------------
DROP TABLE IF EXISTS `user_role`;
CREATE TABLE `user_role`  (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `id_user` bigint NULL DEFAULT NULL,
  `id_role` bigint NULL DEFAULT NULL,
  `is_active` int NULL DEFAULT NULL,
  `create_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_date` datetime NULL DEFAULT NULL,
  `last_update_user` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `last_update_date` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_id`(`id` ASC) USING BTREE,
  INDEX `idx_id_user`(`id_user` ASC) USING BTREE,
  INDEX `idx_id_role`(`id_role` ASC) USING BTREE,
  INDEX `idx_is_active`(`is_active` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of user_role
-- ----------------------------
INSERT INTO `user_role` VALUES (1, 1, 1, 1, 'administrator', '2026-12-14 19:58:37', NULL, NULL);

SET FOREIGN_KEY_CHECKS = 1;
