package config

import "github.com/jzero-io/jzero-admin/core-engine/config"

type Config struct {
	config.Config
	ModelManager ModelManager `json:",optional"`
}

// ModelManager 模型管理模块配置 (注入 utils.Crypto 与 modelmanager)
type ModelManager struct {
	// AESKey APIKey 等敏感凭证入库加密密钥 (任意非空字符串, 内部 SHA-256 派生为 AES-256 密钥)
	AESKey string `json:",default=gai-default-model-manager-aes-key"`
	// DefaultTimeoutSec 厂商请求默认超时时间(秒), 模型组未配置 timeout_sec 时兜底
	DefaultTimeoutSec int64 `json:",default=60"`
	// DefaultMaxTokens 默认最大输出Token数, claude 必填兜底 (需求文档 7.2)
	DefaultMaxTokens int `json:",default=4096"`
	// UsageBufferSize 用量记录异步落库缓冲队列大小
	UsageBufferSize int `json:",default=1024"`
}
