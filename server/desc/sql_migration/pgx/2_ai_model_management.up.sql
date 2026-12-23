-- AI模型管理: 提供商/模型/授权配额/调用流水 四表
-- 详细设计见 docs/需求文档/模型管理模块/1.模型管理.md

DROP TABLE IF EXISTS "ai_providers";

CREATE TABLE "ai_providers" (
    id bigserial NOT NULL,
    code varchar(64) NOT NULL,
    name varchar(128) NOT NULL,
    driver varchar(32) NOT NULL,
    base_url varchar(255) NOT NULL DEFAULT '',
    api_key varchar(512) NOT NULL DEFAULT '',
    extra_auth jsonb NOT NULL,
    timeout_sec integer NOT NULL DEFAULT 60,
    custom_headers jsonb NOT NULL,
    provider_options jsonb NOT NULL,
    status smallint NOT NULL DEFAULT 1,
    create_time timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

CREATE UNIQUE INDEX uk_provider_code ON "ai_providers" (code);
CREATE INDEX idx_driver_status ON "ai_providers" (driver, status);

CREATE TRIGGER update_ai_providers_update_time BEFORE UPDATE ON "ai_providers"
FOR EACH ROW EXECUTE FUNCTION update_update_time_column();

DROP TABLE IF EXISTS "ai_models";

CREATE TABLE "ai_models" (
    id bigserial NOT NULL,
    provider_id bigint NOT NULL,
    code varchar(64) NOT NULL,
    name varchar(128) NOT NULL,
    model_name varchar(128) NOT NULL,
    api_protocol varchar(32) NOT NULL DEFAULT 'default',
    context_window integer NOT NULL DEFAULT 32768,
    max_output_tokens integer NOT NULL DEFAULT 0,
    support_function_call smallint NOT NULL DEFAULT 1,
    support_thinking smallint NOT NULL DEFAULT 0,
    support_vision smallint NOT NULL DEFAULT 0,
    support_prefix_cache smallint NOT NULL DEFAULT 0,
    server_tools jsonb NOT NULL,
    temperature real NOT NULL DEFAULT -1,
    top_p real NOT NULL DEFAULT -1,
    model_options jsonb NOT NULL,
    status smallint NOT NULL DEFAULT 1,
    create_time timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

CREATE UNIQUE INDEX uk_model_code ON "ai_models" (code);
CREATE INDEX idx_provider_status ON "ai_models" (provider_id, status);
CREATE INDEX idx_capabilities ON "ai_models" (support_function_call, support_thinking, support_vision);

CREATE TRIGGER update_ai_models_update_time BEFORE UPDATE ON "ai_models"
FOR EACH ROW EXECUTE FUNCTION update_update_time_column();

DROP TABLE IF EXISTS "ai_model_grants";

CREATE TABLE "ai_model_grants" (
    id bigserial NOT NULL,
    uuid varchar(36) NOT NULL,
    subject_type varchar(16) NOT NULL,
    subject_uuid varchar(36) NOT NULL,
    target_type varchar(16) NOT NULL,
    target_id bigint NOT NULL,
    quota_tokens bigint NOT NULL DEFAULT -1,
    used_tokens bigint NOT NULL DEFAULT 0,
    reset_policy varchar(16) NOT NULL DEFAULT 'never',
    last_reset_time timestamp DEFAULT NULL,
    expire_time timestamp DEFAULT NULL,
    status varchar(1) NOT NULL DEFAULT '1',
    created_by varchar(36) NOT NULL,
    create_time timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

CREATE UNIQUE INDEX uk_grant_uuid ON "ai_model_grants" (uuid);
CREATE UNIQUE INDEX uk_subject_target ON "ai_model_grants" (subject_type, subject_uuid, target_type, target_id);
CREATE INDEX idx_grant_target ON "ai_model_grants" (target_type, target_id, status);

CREATE TRIGGER update_ai_model_grants_update_time BEFORE UPDATE ON "ai_model_grants"
FOR EACH ROW EXECUTE FUNCTION update_update_time_column();

DROP TABLE IF EXISTS "ai_model_usage_logs";

CREATE TABLE "ai_model_usage_logs" (
    id bigserial NOT NULL,
    request_uuid varchar(36) NOT NULL,
    upstream_request_id varchar(128) NOT NULL DEFAULT '',
    user_uuid varchar(36) NOT NULL,
    grant_id bigint NOT NULL,
    agent_code varchar(64) NOT NULL DEFAULT '',
    session_id varchar(64) NOT NULL DEFAULT '',
    provider_id bigint NOT NULL,
    model_id bigint NOT NULL,
    model_code varchar(64) NOT NULL,
    is_stream smallint NOT NULL DEFAULT 0,
    prompt_tokens integer NOT NULL DEFAULT 0,
    completion_tokens integer NOT NULL DEFAULT 0,
    cached_tokens integer NOT NULL DEFAULT 0,
    reasoning_tokens integer NOT NULL DEFAULT 0,
    total_tokens integer NOT NULL DEFAULT 0,
    latency_ms integer NOT NULL DEFAULT 0,
    status varchar(16) NOT NULL DEFAULT 'success',
    error_msg varchar(512) NOT NULL DEFAULT '',
    create_time timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);

CREATE UNIQUE INDEX uk_request_uuid ON "ai_model_usage_logs" (request_uuid);
CREATE INDEX idx_user_time ON "ai_model_usage_logs" (user_uuid, create_time);
CREATE INDEX idx_model_time ON "ai_model_usage_logs" (model_id, create_time);
CREATE INDEX idx_usage_grant_id ON "ai_model_usage_logs" (grant_id);
