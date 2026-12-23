CREATE TABLE `ai_agent_sessions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '会话ID',
  `uuid` varchar(36) NOT NULL COMMENT '会话UUID（对外暴露）',
  `agent_uuid` varchar(36) NOT NULL COMMENT '所属智能体 ai_agents.uuid',
  `user_uuid` varchar(36) NOT NULL COMMENT '创建者 manage_user.uuid',
  `title` varchar(128) NOT NULL DEFAULT '新会话' COMMENT '会话标题（首条用户消息截断生成，可手动改名）',
  `model_code` varchar(64) NOT NULL DEFAULT '' COMMENT '当前使用模型 ai_models.code（创建时取 agent 默认模型，可改）',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态: 1-正常, 2-只读(agent已删除), 0-禁用',
  `generating` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否正在流式生成中（并发拒绝开关）',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '软删时间',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_session_uuid` (`uuid`),
  KEY `idx_agent_update` (`agent_uuid`, `update_time`),
  KEY `idx_user_update` (`user_uuid`, `update_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='智能体会话表';
