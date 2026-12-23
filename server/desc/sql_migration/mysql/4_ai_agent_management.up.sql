-- 智能体管理: 智能体/会话/消息 三表
-- 详细设计见 docs/需求文档/智能体管理/1.智能体管理.md

DROP TABLE IF EXISTS `ai_agents`;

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

DROP TABLE IF EXISTS `ai_agent_sessions`;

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

DROP TABLE IF EXISTS `ai_agent_messages`;

CREATE TABLE `ai_agent_messages` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '消息ID（即 SSE done 事件返回的 messageId）',
  `session_uuid` varchar(36) NOT NULL COMMENT '所属会话 ai_agent_sessions.uuid',
  `role` varchar(16) NOT NULL COMMENT '角色: user, assistant（冗余字段，便于过滤与分页）',
  `content` json NOT NULL COMMENT '消息内容 content_blocks JSON（JSONL 风格，一条消息一行）',
  `model_code` varchar(64) NOT NULL DEFAULT '' COMMENT '实际使用的模型 ai_models.code（仅 assistant 消息记录）',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_session_id` (`session_uuid`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='智能体会话消息表';
