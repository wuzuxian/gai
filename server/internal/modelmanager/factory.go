package modelmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/bytedance/sonic"
	"github.com/cloudwego/eino-ext/components/model/agenticark"
	"github.com/cloudwego/eino-ext/components/model/agenticclaude"
	"github.com/cloudwego/eino-ext/components/model/agenticdeepseek"
	"github.com/cloudwego/eino-ext/components/model/agenticgemini"
	"github.com/cloudwego/eino-ext/components/model/agenticopenai"
	"github.com/cloudwego/eino-ext/components/model/agenticqwen"
	"github.com/cloudwego/eino/components/model"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"
	volcresponses "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model/responses"
	"github.com/zeromicro/go-zero/core/logx"
	genai "google.golang.org/genai"
)

// BuildModelConfig 工厂构建参数
type BuildModelConfig struct {
	// DefaultTimeoutSec 默认请求超时(秒)
	DefaultTimeoutSec int64
	// DefaultMaxTokens 默认最大输出Token (claude 必填兜底)
	DefaultMaxTokens int
}

// ModelFactory 实例化工厂: driver + api_protocol -> model.AgenticModel
type ModelFactory func(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error)

var registry = map[string]ModelFactory{}

func register(driver, protocol string, f ModelFactory) {
	registry[driver+"|"+protocol] = f
}

func init() {
	register("ark", "default", newArkModel)
	register("ark", "responses", newArkModel)
	register("claude", "default", newClaudeModel)
	register("deepseek", "default", newDeepSeekModel)
	register("gemini", "default", newGeminiModel)
	register("openai", "responses", newOpenAIResponsesModel)
	register("openai", "chat", newOpenAIChatModel)
	register("qwen", "default", newQwenModel)
}

// BuildModel 按驱动与协议实例化原生 AgenticModel
func BuildModel(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error) {
	key := lm.Driver + "|" + lm.ApiProtocol
	factory, ok := registry[key]
	if !ok {
		// 协议 default 兜底
		factory, ok = registry[lm.Driver+"|default"]
	}
	if !ok {
		return nil, fmt.Errorf("unsupported model driver [%s] or api_protocol [%s]", lm.Driver, lm.ApiProtocol)
	}
	return factory(ctx, lm, cfg)
}

// ---- JSON 工具 ----

func decodeOptions(lm *LoadedModel, opts any) {
	// 提供商级参数先解码, 模型级参数覆盖同名字段
	if len(lm.ProviderOptions) > 0 {
		raw, err := json.Marshal(lm.ProviderOptions)
		if err == nil {
			if err = sonic.Unmarshal(raw, opts); err != nil {
				logx.Errorf("modelmanager: decode provider options failed: %v", err)
			}
		}
	}
	if len(lm.ModelOptions) > 0 {
		raw, err := json.Marshal(lm.ModelOptions)
		if err == nil {
			if err = sonic.Unmarshal(raw, opts); err != nil {
				logx.Errorf("modelmanager: decode model options failed: %v", err)
			}
		}
	}
}

func timeoutSec(lm *LoadedModel, cfg BuildModelConfig) int64 {
	if lm.TimeoutSec > 0 {
		return lm.TimeoutSec
	}
	if cfg.DefaultTimeoutSec > 0 {
		return cfg.DefaultTimeoutSec
	}
	return 60
}

func timeoutDuration(lm *LoadedModel, cfg BuildModelConfig) time.Duration {
	return time.Duration(timeoutSec(lm, cfg)) * time.Second
}

func durationPtr(d time.Duration) *time.Duration {
	return &d
}

func intPtr(v int64, skip int64) *int {
	if v <= skip {
		return nil
	}
	iv := int(v)
	return &iv
}

func float32Ptr(v float64, skip float64) *float32 {
	if v <= skip {
		return nil
	}
	fv := float32(v)
	return &fv
}

// ---- 各厂商选项 (需求文档 3.1 驱动与协议映射表) ----

type arkOptions struct {
	Region          string `json:"region"`
	ServiceTier     string `json:"service_tier"`
	AccessKey       string `json:"access_key"`
	SecretKey       string `json:"secret_key"`
	EnableThinking  *bool  `json:"enable_thinking"`
	EnableAutoCache bool   `json:"enable_auto_cache"`
	PromptCacheKey  string `json:"prompt_cache_key"`
	ExpireAtSec     *int64 `json:"expire_at_sec"`
	RetryTimes      *int   `json:"retry_times"`
}

var arkServiceTiers = map[string]volcresponses.ResponsesServiceTier_Enum{
	"auto":    volcresponses.ResponsesServiceTier_auto,
	"default": volcresponses.ResponsesServiceTier_default,
	"fast":    volcresponses.ResponsesServiceTier_fast,
}

func newArkModel(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error) {
	var opts arkOptions
	decodeOptions(lm, &opts)

	am := &agenticark.Config{
		BaseURL:         lm.BaseURL,
		APIKey:          lm.APIKey,
		AccessKey:       opts.AccessKey,
		SecretKey:       opts.SecretKey,
		Model:           lm.UpstreamModelName,
		CustomHeaders:   lm.CustomHeaders,
		EnableAutoCache: opts.EnableAutoCache,
		PromptCacheKey:  opts.PromptCacheKey,
		ExpireAtSec:     opts.ExpireAtSec,
		RetryTimes:      opts.RetryTimes,
		MaxTokens:       intPtr(lm.MaxOutputTokens, 0),
		Temperature:     float32Ptr(lm.Temperature, -1),
		TopP:            float32Ptr(lm.TopP, -1),
		Timeout:         durationPtr(timeoutDuration(lm, cfg)),
	}
	if opts.Region != "" {
		am.Region = opts.Region
	}
	if tier, ok := arkServiceTiers[opts.ServiceTier]; ok {
		am.ServiceTier = &tier
	}
	if opts.EnableThinking != nil {
		thinkingType := volcresponses.ThinkingType_disabled
		if *opts.EnableThinking {
			thinkingType = volcresponses.ThinkingType_enabled
		}
		am.Thinking = &volcresponses.ResponsesThinking{Type: thinkingType.Enum()}
	}
	return agenticark.New(ctx, am)
}

type claudeBedrockOptions struct {
	AccessKey       string `json:"access_key"`
	SecretAccessKey string `json:"secret_access_key"`
	SessionToken    string `json:"session_token"`
	Profile         string `json:"profile"`
	Region          string `json:"region"`
}

type claudeVertexOptions struct {
	ProjectID string `json:"project_id"`
	Region    string `json:"region"`
}

type claudeOptions struct {
	AuthToken            string                `json:"auth_token"`
	ByBedrock            *claudeBedrockOptions `json:"by_bedrock"`
	ByGoogleVertexAI     *claudeVertexOptions  `json:"by_google_vertex_ai"`
	EnableThinking       *bool                 `json:"enable_thinking"`
	ThinkingBudgetTokens int64                 `json:"thinking_budget_tokens"`
	EnableAutoCache      bool                  `json:"enable_auto_cache"`
	ExtraFields          map[string]any        `json:"extra_fields"`
}

func newClaudeModel(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error) {
	var opts claudeOptions
	decodeOptions(lm, &opts)

	// MaxTokens 为 claude 必填项, 未配置时兜底默认值 (需求文档 7.2)
	maxTokens := cfg.DefaultMaxTokens
	if lm.MaxOutputTokens > 0 {
		maxTokens = int(lm.MaxOutputTokens)
	}

	am := &agenticclaude.Config{
		BaseURL:       lm.BaseURL,
		APIKey:        lm.APIKey,
		AuthToken:     opts.AuthToken,
		Model:         lm.UpstreamModelName,
		MaxTokens:     maxTokens,
		CustomHeaders: lm.CustomHeaders,
		ExtraFields:   opts.ExtraFields,
	}
	if t := timeoutDuration(lm, cfg); t > 0 {
		am.RequestTimeout = t
	}
	if opts.ByBedrock != nil {
		am.ByBedrock = &agenticclaude.BedrockConfig{
			AccessKey:       opts.ByBedrock.AccessKey,
			SecretAccessKey: opts.ByBedrock.SecretAccessKey,
			SessionToken:    opts.ByBedrock.SessionToken,
			Profile:         opts.ByBedrock.Profile,
			Region:          opts.ByBedrock.Region,
		}
	}
	if opts.ByGoogleVertexAI != nil {
		am.ByGoogleVertexAI = &agenticclaude.GoogleVertexAIConfig{
			ProjectID: opts.ByGoogleVertexAI.ProjectID,
			Region:    opts.ByGoogleVertexAI.Region,
		}
	}
	if opts.EnableThinking != nil {
		if *opts.EnableThinking && opts.ThinkingBudgetTokens > 0 {
			am.Thinking = &anthropic.ThinkingConfigParamUnion{
				OfEnabled: &anthropic.ThinkingConfigEnabledParam{BudgetTokens: opts.ThinkingBudgetTokens},
			}
		} else {
			am.Thinking = &anthropic.ThinkingConfigParamUnion{
				OfDisabled: &anthropic.ThinkingConfigDisabledParam{},
			}
		}
	}
	if opts.EnableAutoCache {
		am.CacheControl = &anthropic.CacheControlEphemeralParam{}
	}
	return agenticclaude.New(ctx, am)
}

type deepSeekOptions struct {
	PresencePenalty    *float32 `json:"presence_penalty"`
	FrequencyPenalty   *float32 `json:"frequency_penalty"`
	ResponseFormatType string   `json:"response_format_type"`
	LogProbs           *bool    `json:"log_probs"`
	TopLogProbs        *int     `json:"top_log_probs"`
	Stop               []string `json:"stop"`
}

func newDeepSeekModel(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error) {
	var opts deepSeekOptions
	decodeOptions(lm, &opts)

	am := &agenticdeepseek.Config{
		BaseURL:          lm.BaseURL,
		APIKey:           lm.APIKey,
		Model:            lm.UpstreamModelName,
		MaxTokens:        intPtr(lm.MaxOutputTokens, 0),
		Temperature:      float32Ptr(lm.Temperature, -1),
		TopP:             float32Ptr(lm.TopP, -1),
		Stop:             opts.Stop,
		PresencePenalty:  opts.PresencePenalty,
		FrequencyPenalty: opts.FrequencyPenalty,
		LogProbs:         opts.LogProbs,
		TopLogProbs:      opts.TopLogProbs,
	}
	if t := timeoutDuration(lm, cfg); t > 0 {
		am.Timeout = t
	}
	if opts.ResponseFormatType != "" {
		am.ResponseFormatType = agenticdeepseek.ResponseFormatType(opts.ResponseFormatType)
	}
	return agenticdeepseek.New(ctx, am)
}

type geminiOptions struct {
	APIKey             string   `json:"api_key"`
	Project            string   `json:"project"`
	Location           string   `json:"location"`
	Backend            string   `json:"backend"` // gemini_api(默认) / vertex_ai
	TopK               *int32   `json:"top_k"`
	IncludeThoughts    bool     `json:"include_thoughts"`
	ThinkingBudget     *int32   `json:"thinking_budget"`
	ResponseModalities []string `json:"response_modalities"`
}

func newGeminiModel(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error) {
	var opts geminiOptions
	decodeOptions(lm, &opts)

	// gemini 需先初始化 genai.Client 再传入 Config (需求文档 7.2)
	apiKey := lm.APIKey
	if opts.APIKey != "" {
		apiKey = opts.APIKey
	}
	cc := &genai.ClientConfig{APIKey: apiKey}
	if opts.Backend == "vertex_ai" {
		cc.Backend = genai.BackendVertexAI
		cc.Project = opts.Project
		cc.Location = opts.Location
	} else {
		cc.Backend = genai.BackendGeminiAPI
	}
	if t := timeoutDuration(lm, cfg); t > 0 {
		cc.HTTPOptions.Timeout = durationPtr(t)
	}
	client, err := genai.NewClient(ctx, cc)
	if err != nil {
		return nil, fmt.Errorf("gemini new client failed: %w", err)
	}

	am := &agenticgemini.Config{
		Client:         client,
		Model:          lm.UpstreamModelName,
		MaxTokens:      intPtr(lm.MaxOutputTokens, 0),
		Temperature:    float32Ptr(lm.Temperature, -1),
		TopP:           float32Ptr(lm.TopP, -1),
		TopK:           opts.TopK,
		ThinkingConfig: &genai.ThinkingConfig{IncludeThoughts: opts.IncludeThoughts, ThinkingBudget: opts.ThinkingBudget},
	}
	for _, m := range opts.ResponseModalities {
		am.ResponseModalities = append(am.ResponseModalities, genai.Modality(m))
	}
	return agenticgemini.New(ctx, am)
}

type openAIResponsesOptions struct {
	ByAzure              bool           `json:"by_azure"`
	APIVersion           string         `json:"api_version"`
	MaxRetries           *int           `json:"max_retries"`
	ReasoningEffort      string         `json:"reasoning_effort"`
	EnableAutoCache      bool           `json:"enable_auto_cache"`
	PromptCacheRetention string         `json:"prompt_cache_retention"`
	Include              []string       `json:"include"`
	ExtraFields          map[string]any `json:"extra_fields"`
}

func newOpenAIResponsesModel(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error) {
	var opts openAIResponsesOptions
	decodeOptions(lm, &opts)

	// ByAzure 时必须校验 APIVersion 非空 (需求文档 7.2)
	if opts.ByAzure && opts.APIVersion == "" {
		return nil, fmt.Errorf("model [%s] by_azure requires api_version in options", lm.ModelCode)
	}

	am := &agenticopenai.ResponsesConfig{
		ByAzure:         opts.ByAzure,
		BaseURL:         lm.BaseURL,
		APIKey:          lm.APIKey,
		Model:           lm.UpstreamModelName,
		MaxTokens:       intPtr(lm.MaxOutputTokens, 0),
		Temperature:     float32Ptr(lm.Temperature, -1),
		TopP:            float32Ptr(lm.TopP, -1),
		MaxRetries:      opts.MaxRetries,
		EnableAutoCache: opts.EnableAutoCache,
		CustomHeaders:   lm.CustomHeaders,
		ExtraFields:     opts.ExtraFields,
		Timeout:         durationPtr(timeoutDuration(lm, cfg)),
	}
	if opts.ReasoningEffort != "" {
		am.Reasoning = &responses.ReasoningParam{Effort: shared.ReasoningEffort(opts.ReasoningEffort)}
	}
	if opts.PromptCacheRetention != "" {
		retention := responses.ResponseNewParamsPromptCacheRetention(opts.PromptCacheRetention)
		am.PromptCacheRetention = &retention
	}
	for _, include := range opts.Include {
		am.Include = append(am.Include, responses.ResponseIncludable(include))
	}
	return agenticopenai.NewResponsesModel(ctx, am)
}

type openAIChatOptions struct {
	ByAzure          bool           `json:"by_azure"`
	APIVersion       string         `json:"api_version"`
	PresencePenalty  *float32       `json:"presence_penalty"`
	FrequencyPenalty *float32       `json:"frequency_penalty"`
	LogProbs         bool           `json:"log_probs"`
	TopLogProbs      int            `json:"top_log_probs"`
	Stop             []string       `json:"stop"`
	ExtraFields      map[string]any `json:"extra_fields"`
}

func newOpenAIChatModel(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error) {
	var opts openAIChatOptions
	decodeOptions(lm, &opts)

	// ByAzure 时必须校验 APIVersion 非空 (需求文档 7.2)
	if opts.ByAzure && opts.APIVersion == "" {
		return nil, fmt.Errorf("model [%s] by_azure requires api_version in options", lm.ModelCode)
	}

	am := &agenticopenai.ChatConfig{
		ByAzure:             opts.ByAzure,
		APIVersion:          opts.APIVersion,
		BaseURL:             lm.BaseURL,
		APIKey:              lm.APIKey,
		Model:               lm.UpstreamModelName,
		MaxCompletionTokens: intPtr(lm.MaxOutputTokens, 0),
		Temperature:         float32Ptr(lm.Temperature, -1),
		TopP:                float32Ptr(lm.TopP, -1),
		Stop:                opts.Stop,
		PresencePenalty:     opts.PresencePenalty,
		FrequencyPenalty:    opts.FrequencyPenalty,
		LogProbs:            opts.LogProbs,
		TopLogProbs:         opts.TopLogProbs,
		CustomHeaders:       lm.CustomHeaders,
		ExtraFields:         opts.ExtraFields,
	}
	if t := timeoutDuration(lm, cfg); t > 0 {
		am.Timeout = t
	}
	return agenticopenai.NewChatModel(ctx, am)
}

type qwenOptions struct {
	EnableThinking   *bool    `json:"enable_thinking"`
	PreserveThinking *bool    `json:"preserve_thinking"`
	Seed             *int     `json:"seed"`
	Modalities       []string `json:"modalities"`
	PresencePenalty  *float32 `json:"presence_penalty"`
	FrequencyPenalty *float32 `json:"frequency_penalty"`
}

func newQwenModel(ctx context.Context, lm *LoadedModel, cfg BuildModelConfig) (model.AgenticModel, error) {
	var opts qwenOptions
	decodeOptions(lm, &opts)

	am := &agenticqwen.Config{
		BaseURL:          lm.BaseURL,
		APIKey:           lm.APIKey,
		Model:            lm.UpstreamModelName,
		MaxTokens:        intPtr(lm.MaxOutputTokens, 0),
		Temperature:      float32Ptr(lm.Temperature, -1),
		TopP:             float32Ptr(lm.TopP, -1),
		PresencePenalty:  opts.PresencePenalty,
		FrequencyPenalty: opts.FrequencyPenalty,
		Seed:             opts.Seed,
		EnableThinking:   opts.EnableThinking,
		PreserveThinking: opts.PreserveThinking,
	}
	for _, m := range opts.Modalities {
		am.Modalities = append(am.Modalities, agenticqwen.Modality(m))
	}
	if t := timeoutDuration(lm, cfg); t > 0 {
		am.Timeout = t
	}
	return agenticqwen.New(ctx, am)
}
