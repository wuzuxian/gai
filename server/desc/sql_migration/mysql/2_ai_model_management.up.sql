-- AI模型管理: 提供商/模型/授权配额/调用流水 四表
-- 详细设计见 docs/需求文档/模型管理模块/1.模型管理.md

DROP TABLE IF EXISTS `ai_providers`;

CREATE TABLE `ai_providers` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '提供商ID',
  `code` varchar(64) NOT NULL COMMENT '提供商唯一标识，如 volc-prod, anthropic-main, openai-corp',
  `name` varchar(128) NOT NULL COMMENT '展示名称',
  `driver` varchar(32) NOT NULL COMMENT '底层驱动类型: ark, claude, deepseek, gemini, openai, qwen',
  `base_url` varchar(255) NOT NULL DEFAULT '' COMMENT '自定义API网关地址',
  `api_key` varchar(512) NOT NULL DEFAULT '' COMMENT '通用 APIKey / AuthToken (生产环境建议应用层 AES 加密存储)',
  `extra_auth` json NOT NULL COMMENT '扩展鉴权: Ark的access_key/secret_key, Claude的Bedrock/Vertex配置等',
  `timeout_sec` int NOT NULL DEFAULT 60 COMMENT '请求超时时间(秒)',
  `custom_headers` json NOT NULL COMMENT '提供商级公共HTTP请求头 map[string]string',
  `provider_options` json NOT NULL COMMENT '提供商级特有参数: 如 OpenAI的ByAzure/APIVersion, Ark的Region',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态: 1-启用, 0-禁用',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_provider_code` (`code`),
  KEY `idx_driver_status` (`driver`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='AI模型提供商与凭证表';

DROP TABLE IF EXISTS `ai_models`;

CREATE TABLE `ai_models` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '模型ID',
  `provider_id` bigint unsigned NOT NULL COMMENT '关联 ai_providers.id',
  `code` varchar(64) NOT NULL COMMENT '业务调用唯一标识，如 gpt-4o-chat, doubao-seed-thinking',
  `name` varchar(128) NOT NULL COMMENT '模型展示名称',
  `model_name` varchar(128) NOT NULL COMMENT '实际传递给上游API的模型名/EndpointID',
  `api_protocol` varchar(32) NOT NULL DEFAULT 'default' COMMENT '接口协议: default, responses, chat',
  `context_window` int NOT NULL DEFAULT 32768 COMMENT '最大上下文窗口(Token)',
  `max_output_tokens` int NOT NULL DEFAULT 0 COMMENT '默认最大输出Token数 (0表示使用模型默认)',
  `support_function_call` tinyint(1) NOT NULL DEFAULT 1 COMMENT '是否支持Function Tool调用',
  `support_thinking` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否支持深度思考/推理模式',
  `support_vision` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否支持图像输入',
  `support_prefix_cache` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否支持显式/自动前缀缓存',
  `server_tools` json NOT NULL COMMENT '支持的内置ServerTools列表，如 ["web_search", "code_execution"]',
  `temperature` float NOT NULL DEFAULT -1 COMMENT '默认采样温度 (-1表示使用模型默认)',
  `top_p` float NOT NULL DEFAULT -1 COMMENT '默认核采样阈值 (-1表示使用模型默认)',
  `model_options` json NOT NULL COMMENT '模型专属配置: 如 Thinking预算、AutoCache开关、ExtraFields等',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态: 1-启用, 0-禁用',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_model_code` (`code`),
  KEY `idx_provider_status` (`provider_id`, `status`),
  KEY `idx_capabilities` (`support_function_call`, `support_thinking`, `support_vision`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='AI具体模型与能力配置表';

DROP TABLE IF EXISTS `ai_model_grants`;

CREATE TABLE `ai_model_grants` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '授权记录ID',
  `uuid` varchar(36) NOT NULL COMMENT '授权记录UUID',
  `subject_type` varchar(16) NOT NULL COMMENT '主体类型: role-角色, user-个人',
  `subject_uuid` varchar(36) NOT NULL COMMENT '对应 manage_role.uuid 或 manage_user.uuid',
  `target_type` varchar(16) NOT NULL COMMENT '客体类型: provider-整个模型组, model-单个模型',
  `target_id` bigint unsigned NOT NULL COMMENT '对应 ai_providers.id 或 ai_models.id',
  `quota_tokens` bigint NOT NULL DEFAULT -1 COMMENT '总配额Token数 (-1表示不限制, 0表示禁止使用; 前端按百万Token输入，入库乘以1,000,000存精确值)',
  `used_tokens` bigint NOT NULL DEFAULT 0 COMMENT '已消耗Token总数',
  `reset_policy` varchar(16) NOT NULL DEFAULT 'never' COMMENT '重置策略: never-永久总额度, monthly-每月重置, daily-每日重置',
  `last_reset_time` timestamp NULL DEFAULT NULL COMMENT '上次额度重置时间',
  `expire_time` timestamp NULL DEFAULT NULL COMMENT '授权过期时间 (NULL表示永久有效)',
  `status` varchar(1) NOT NULL DEFAULT '1' COMMENT '状态: 1-启用, 0-禁用',
  `created_by` varchar(36) NOT NULL COMMENT '配置人(管理员) manage_user.uuid',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_grant_uuid` (`uuid`),
  UNIQUE KEY `uk_subject_target` (`subject_type`, `subject_uuid`, `target_type`, `target_id`),
  KEY `idx_target` (`target_type`, `target_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='AI模型授权与Token配额表';

DROP TABLE IF EXISTS `ai_model_usage_logs`;

CREATE TABLE `ai_model_usage_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '日志ID',
  `request_uuid` varchar(36) NOT NULL COMMENT '内部请求追踪ID',
  `upstream_request_id` varchar(128) NOT NULL DEFAULT '' COMMENT '上游厂商返回的RequestID',
  `user_uuid` varchar(36) NOT NULL COMMENT '发起调用的 manage_user.uuid',
  `grant_id` bigint unsigned NOT NULL COMMENT '本次扣减命中的 ai_model_grants.id',
  `agent_code` varchar(64) NOT NULL DEFAULT '' COMMENT '所属Agent/工作流标识',
  `session_id` varchar(64) NOT NULL DEFAULT '' COMMENT '多轮对话会话ID',
  `provider_id` bigint unsigned NOT NULL COMMENT '提供商ID',
  `model_id` bigint unsigned NOT NULL COMMENT '模型ID',
  `model_code` varchar(64) NOT NULL COMMENT '调用时的模型Code',
  `is_stream` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否流式调用: 1-Stream, 0-Generate',
  `prompt_tokens` int NOT NULL DEFAULT 0 COMMENT '输入Token数',
  `completion_tokens` int NOT NULL DEFAULT 0 COMMENT '输出Token数',
  `cached_tokens` int NOT NULL DEFAULT 0 COMMENT '缓存命中Token数',
  `reasoning_tokens` int NOT NULL DEFAULT 0 COMMENT '深度思考推理Token数',
  `total_tokens` int NOT NULL DEFAULT 0 COMMENT '总计Token数',
  `latency_ms` int NOT NULL DEFAULT 0 COMMENT '总耗时(毫秒)',
  `status` varchar(16) NOT NULL DEFAULT 'success' COMMENT '状态: success, failed, quota_exceeded',
  `error_msg` varchar(512) NOT NULL DEFAULT '' COMMENT '失败原因摘要',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_request_uuid` (`request_uuid`),
  KEY `idx_user_time` (`user_uuid`, `create_time`),
  KEY `idx_model_time` (`model_id`, `create_time`),
  KEY `idx_grant_id` (`grant_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='AI模型调用与Token使用明细表';
