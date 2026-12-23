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
