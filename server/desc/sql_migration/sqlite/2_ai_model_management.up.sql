-- AI模型管理: 提供商/模型/授权配额/调用流水 四表
-- 详细设计见 docs/需求文档/模型管理模块/1.模型管理.md

DROP TABLE IF EXISTS ai_providers;

CREATE TABLE ai_providers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    driver TEXT NOT NULL,
    base_url TEXT NOT NULL DEFAULT '',
    api_key TEXT NOT NULL DEFAULT '',
    extra_auth TEXT NOT NULL,
    timeout_sec INTEGER NOT NULL DEFAULT 60,
    custom_headers TEXT NOT NULL,
    provider_options TEXT NOT NULL,
    status INTEGER NOT NULL DEFAULT 1,
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_driver_status ON ai_providers (driver, status);

DROP TABLE IF EXISTS ai_models;

CREATE TABLE ai_models (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider_id INTEGER NOT NULL,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    model_name TEXT NOT NULL,
    api_protocol TEXT NOT NULL DEFAULT 'default',
    context_window INTEGER NOT NULL DEFAULT 32768,
    max_output_tokens INTEGER NOT NULL DEFAULT 0,
    support_function_call INTEGER NOT NULL DEFAULT 1,
    support_thinking INTEGER NOT NULL DEFAULT 0,
    support_vision INTEGER NOT NULL DEFAULT 0,
    support_prefix_cache INTEGER NOT NULL DEFAULT 0,
    server_tools TEXT NOT NULL,
    temperature REAL NOT NULL DEFAULT -1,
    top_p REAL NOT NULL DEFAULT -1,
    model_options TEXT NOT NULL,
    status INTEGER NOT NULL DEFAULT 1,
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_provider_status ON ai_models (provider_id, status);
CREATE INDEX idx_capabilities ON ai_models (support_function_call, support_thinking, support_vision);

DROP TABLE IF EXISTS ai_model_grants;

CREATE TABLE ai_model_grants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uuid TEXT NOT NULL UNIQUE,
    subject_type TEXT NOT NULL,
    subject_uuid TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id INTEGER NOT NULL,
    quota_tokens INTEGER NOT NULL DEFAULT -1,
    used_tokens INTEGER NOT NULL DEFAULT 0,
    reset_policy TEXT NOT NULL DEFAULT 'never',
    last_reset_time DATETIME DEFAULT NULL,
    expire_time DATETIME DEFAULT NULL,
    status TEXT NOT NULL DEFAULT '1',
    created_by TEXT NOT NULL,
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX uk_subject_target ON ai_model_grants (subject_type, subject_uuid, target_type, target_id);
CREATE INDEX idx_grant_target ON ai_model_grants (target_type, target_id, status);

DROP TABLE IF EXISTS ai_model_usage_logs;

CREATE TABLE ai_model_usage_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    request_uuid TEXT NOT NULL UNIQUE,
    upstream_request_id TEXT NOT NULL DEFAULT '',
    user_uuid TEXT NOT NULL,
    grant_id INTEGER NOT NULL,
    agent_code TEXT NOT NULL DEFAULT '',
    session_id TEXT NOT NULL DEFAULT '',
    provider_id INTEGER NOT NULL,
    model_id INTEGER NOT NULL,
    model_code TEXT NOT NULL,
    is_stream INTEGER NOT NULL DEFAULT 0,
    prompt_tokens INTEGER NOT NULL DEFAULT 0,
    completion_tokens INTEGER NOT NULL DEFAULT 0,
    cached_tokens INTEGER NOT NULL DEFAULT 0,
    reasoning_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens INTEGER NOT NULL DEFAULT 0,
    latency_ms INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'success',
    error_msg TEXT NOT NULL DEFAULT '',
    create_time DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_user_time ON ai_model_usage_logs (user_uuid, create_time);
CREATE INDEX idx_model_time ON ai_model_usage_logs (model_id, create_time);
CREATE INDEX idx_usage_grant_id ON ai_model_usage_logs (grant_id);
