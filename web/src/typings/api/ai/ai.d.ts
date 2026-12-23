declare namespace Api {
  /**
   * namespace Ai
   *
   * backend api module: "ai"
   */
  namespace Ai {
    type Driver = 'ark' | 'claude' | 'deepseek' | 'gemini' | 'openai' | 'qwen';

    type ApiProtocol = 'default' | 'responses' | 'chat';

    type ResetPolicy = 'never' | 'monthly' | 'daily';

    type SubjectType = 'role' | 'user';

    type TargetType = 'provider' | 'model';

    /** 授权状态："1"-启用，"0"-禁用 */
    type GrantStatus = '0' | '1';

    type CallStatus = 'success' | 'failed' | 'quota_exceeded';

    // ========== 模型组 (Provider) ==========
    type ProviderRecord = {
      id: number;
      code: string;
      name: string;
      driver: Driver;
      baseUrl: string;
      apiKey: string;
      /** JSON 对象字符串 */
      extraAuth: string;
      timeoutSec: number;
      /** JSON 对象字符串 */
      customHeaders: string;
      /** JSON 对象字符串 */
      providerOptions: string;
      status: number;
      createTime: string;
      updateTime: string;
      modelCount?: number;
    };

    type ProviderList = Common.PaginatingQueryRecord<ProviderRecord>;

    type ProviderSearchParams = CommonType.RecordNullable<
      Pick<ProviderRecord, 'code' | 'name' | 'driver' | 'status'> & Common.CommonSearchParams
    >;

    type ProviderCreateRequest = {
      code: string;
      name: string;
      driver: Driver;
      baseUrl?: string;
      apiKey?: string;
      /** JSON 对象字符串 */
      extraAuth?: string;
      timeoutSec?: number;
      /** JSON 对象字符串 */
      customHeaders?: string;
      /** JSON 对象字符串 */
      providerOptions?: string;
      status?: number;
    };

    type ProviderUpdateRequest = {
      id: number;
      name: string;
      baseUrl?: string;
      apiKey?: string;
      /** JSON 对象字符串 */
      extraAuth?: string;
      timeoutSec?: number;
      /** JSON 对象字符串 */
      customHeaders?: string;
      /** JSON 对象字符串 */
      providerOptions?: string;
      status?: number;
    };

    type ProviderUpdateStatusRequest = {
      id: number;
      status: number;
    };

    type ProviderUpdateStatusResponse = {
      id: number;
      status: number;
    };

    // ========== 具体模型 (Model) ==========
    type ModelRecord = {
      id: number;
      providerId: number;
      providerCode: string;
      providerName: string;
      code: string;
      name: string;
      modelName: string;
      apiProtocol: ApiProtocol;
      contextWindow: number;
      maxOutputTokens: number;
      /** 1-支持，0-不支持 */
      supportFunctionCall: number;
      supportThinking: number;
      supportVision: number;
      supportPrefixCache: number;
      serverTools: string[];
      temperature: number;
      topP: number;
      /** JSON 对象字符串 */
      modelOptions: string;
      status: number;
      createTime: string;
      updateTime: string;
    };

    type ModelList = Common.PaginatingQueryRecord<ModelRecord>;

    type ModelSearchParams = CommonType.RecordNullable<
      Pick<
        ModelRecord,
        | 'providerId'
        | 'code'
        | 'name'
        | 'apiProtocol'
        | 'supportFunctionCall'
        | 'supportThinking'
        | 'supportVision'
        | 'supportPrefixCache'
        | 'status'
      > &
        Common.CommonSearchParams
    >;

    type ModelCreateRequest = {
      providerId: number;
      code: string;
      name: string;
      modelName: string;
      apiProtocol?: ApiProtocol;
      contextWindow?: number;
      maxOutputTokens?: number;
      supportFunctionCall?: number;
      supportThinking?: number;
      supportVision?: number;
      supportPrefixCache?: number;
      serverTools?: string[];
      temperature?: number;
      topP?: number;
      /** JSON 对象字符串 */
      modelOptions?: string;
      status?: number;
    };

    type ModelUpdateRequest = {
      id: number;
      providerId?: number;
      name: string;
      modelName: string;
      apiProtocol?: ApiProtocol;
      contextWindow?: number;
      maxOutputTokens?: number;
      supportFunctionCall?: number;
      supportThinking?: number;
      supportVision?: number;
      supportPrefixCache?: number;
      serverTools?: string[];
      temperature?: number;
      topP?: number;
      /** JSON 对象字符串 */
      modelOptions?: string;
      status?: number;
    };

    type ModelTestSnapshot = {
      providerCode: string;
      providerName: string;
      driver: Driver;
      apiProtocol: ApiProtocol;
      upstreamModelName: string;
    };

    type ModelTestResponse = {
      success: boolean;
      latencyMs: number;
      requestId: string;
      finishReason: string;
      errorMessage: string;
      model: ModelTestSnapshot;
    };

    // ========== 权限与百万 Token 配额 (Grant) ==========
    type GrantRecord = {
      uuid: string;
      subjectType: SubjectType;
      subjectName: string;
      targetType: TargetType;
      targetName: string;
      targetCode: string;
      quotaMillionTokens: number;
      usedMillionTokens: number;
      resetPolicy: ResetPolicy;
      lastResetTime: string;
      expireTime: string;
      status: GrantStatus;
      createdBy: string;
      createTime: string;
      updateTime: string;
    };

    type GrantList = Common.PaginatingQueryRecord<GrantRecord>;

    type GrantSearchParams = CommonType.RecordNullable<{
      current: number;
      size: number;
      subjectType: SubjectType;
      subjectUuid: string;
      targetType: TargetType;
      targetId: number;
      status: GrantStatus;
    }>;

    type GrantCreateRequest = {
      subjectType: SubjectType;
      subjectUuid: string;
      targetType: TargetType;
      targetId: number;
      quotaMillionTokens: number;
      resetPolicy?: ResetPolicy;
      expireTime?: string;
      status?: GrantStatus;
    };

    type GrantUpdateRequest = {
      uuid: string;
      quotaMillionTokens?: number;
      resetPolicy?: ResetPolicy;
      expireTime?: string;
      status?: GrantStatus;
    };

    type GrantResetResponse = {
      uuid: string;
      usedMillionTokens: number;
    };

    // ========== 用户与运行时侧 ==========
    type AvailableModelRecord = {
      modelId: number;
      modelCode: string;
      modelName: string;
      providerId: number;
      providerCode: string;
      providerName: string;
      driver: Driver;
      apiProtocol: ApiProtocol;
      contextWindow: number;
      maxOutputTokens: number;
      supportFunctionCall: number;
      supportThinking: number;
      supportVision: number;
      supportPrefixCache: number;
      serverTools: string[];
      grantId: number;
      grantUuid: string;
      grantSource: SubjectType;
      targetType: TargetType;
      quotaMillionTokens: number;
      usedMillionTokens: number;
      remainingMillionTokens: number;
      isAvailable: number;
      resetPolicy: ResetPolicy;
      expireTime: string;
    };

    type AvailableModelsResponse = {
      models: AvailableModelRecord[];
    };

    type UsageLogRecord = {
      requestUuid: string;
      upstreamRequestId: string;
      modelCode: string;
      modelName: string;
      agentCode: string;
      sessionId: string;
      isStream: number;
      promptTokens: number;
      completionTokens: number;
      cachedTokens: number;
      reasoningTokens: number;
      totalTokens: number;
      latencyMs: number;
      status: CallStatus;
      errorMsg: string;
      createTime: string;
    };

    type UsageStats = {
      callCount: number;
      promptMillionTokens: number;
      completionMillionTokens: number;
      cachedMillionTokens: number;
      reasoningMillionTokens: number;
      totalMillionTokens: number;
    };

    type UsageLogsResponse = Common.PaginatingQueryRecord<UsageLogRecord> & {
      stats: UsageStats;
    };

    type UsageLogsSearchParams = CommonType.RecordNullable<
      Pick<UsageLogRecord, 'modelCode' | 'agentCode' | 'status' | 'isStream'> & Common.CommonSearchParams
    > & {
      startTime?: string | null;
      endTime?: string | null;
    };

    // ========== 智能体 (Agent) 管理 ==========
    type AiAgentRecord = {
      uuid: string;
      name: string;
      description: string;
      systemPrompt: string;
      icon: string;
      defaultModelCode: string;
      defaultModelName: string;
      /** 1-默认模型有效，0-已失效（被删除/禁用） */
      defaultModelValid: number;
      status: number;
      sessionCount: number;
      createTime: string;
      updateTime: string;
    };

    type AiAgentList = Common.PaginatingQueryRecord<AiAgentRecord>;

    type AiAgentSearchParams = CommonType.RecordNullable<
      Pick<AiAgentRecord, 'name' | 'description'> & Common.CommonSearchParams
    >;

    type AiAgentCreateRequest = {
      name: string;
      description?: string;
      systemPrompt: string;
      icon?: string;
      defaultModelCode?: string;
    };

    type AiAgentUpdateRequest = AiAgentCreateRequest & {
      uuid: string;
    };

    // ========== 会话 (Session) 管理 ==========
    type AiSessionRecord = {
      uuid: string;
      agentUuid: string;
      title: string;
      modelCode: string;
      /** 1-正常，2-只读（agent 已删除） */
      status: number;
      createTime: string;
      updateTime: string;
    };

    type AiSessionList = Common.PaginatingQueryRecord<AiSessionRecord>;

    type AiSessionCreateRequest = {
      agentUuid: string;
      modelCode?: string;
    };

    // ========== 消息 ==========
    type UserInputText = {
      text: string;
    };

    type AssistantGenText = {
      text: string;
    };

    type AiContentBlock = {
      type: 'user_input_text' | 'assistant_gen_text';
      userInputText?: UserInputText;
      assistantGenText?: AssistantGenText;
    };

    type AiMessageRecord = {
      id: number;
      role: 'user' | 'assistant';
      content: AiContentBlock[];
      modelCode: string;
      createTime: string;
    };

    // ========== SSE 事件 ==========
    type ChatEvent = {
      type: 'delta' | 'reasoning' | 'done' | 'error';
      content?: string;
      /** 思维链增量 (reasoning 事件) */
      reasoning?: string;
      messageId?: number;
      message?: string;
    };
  }
}
