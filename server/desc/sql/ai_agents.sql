CREATE TABLE `ai_agents` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '智能体ID',
  `uuid` varchar(36) NOT NULL COMMENT '智能体UUID（对外暴露）',
  `user_uuid` varchar(36) NOT NULL COMMENT '创建者 manage_user.uuid',
  `name` varchar(128) NOT NULL COMMENT '智能体名称',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '智能体描述',
  `system_prompt` text NOT NULL COMMENT '系统提示词（本期核心自定义项）',
  `icon` varchar(255) NOT NULL DEFAULT '' COMMENT '图标地址，可空',
  `default_model_code` varchar(64) NOT NULL DEFAULT '' COMMENT '默认模型 ai_models.code，空表示未绑定',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态: 1-正常, 0-禁用',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '软删时间',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_agent_uuid` (`uuid`),
  KEY `idx_user_update` (`user_uuid`, `update_time`),
  KEY `idx_default_model` (`default_model_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户自定义智能体表';
