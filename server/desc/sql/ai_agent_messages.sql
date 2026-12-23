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
