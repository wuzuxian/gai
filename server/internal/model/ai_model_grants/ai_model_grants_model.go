package ai_model_grants

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/eddieowens/opts"
	"github.com/jzero-io/jzero/core/stores/modelx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AiModelGrantsModel = (*customAiModelGrantsModel)(nil)

type (
	// AiModelGrantsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAiModelGrantsModel.
	AiModelGrantsModel interface {
		aiModelGrantsModel
		// FindAvailableModels 查询用户(含所属角色)当前可用模型列表,
		// 按 优先级(个人指定模型 > 个人指定模型组 > 角色指定模型 > 角色指定模型组) 去重,
		// 同优先级下优先取剩余额度最多的授权记录, 详见需求文档 5.1
		FindAvailableModels(ctx context.Context, session sqlx.Session, userUUID string, roleUUIDs []string) ([]*AvailableModel, error)
		// FindAvailableModelByCode 同 FindAvailableModels, 但仅返回指定 model_code 的去重后最优授权记录
		FindAvailableModelByCode(ctx context.Context, session sqlx.Session, userUUID string, roleUUIDs []string, modelCode string) (*AvailableModel, error)
		// IncrUsedTokens 并发安全原子扣减: 配额超限或授权失效时返回 false, 详见需求文档 5.2
		IncrUsedTokens(ctx context.Context, session sqlx.Session, grantId uint64, tokens int64) (bool, error)
		// PageGrantDetails 管理端分页查询授权列表, 联表返回主体名称与模型/模型组名称
		PageGrantDetails(ctx context.Context, session sqlx.Session, params *PageGrantsParams) ([]*GrantDetail, int64, error)
	}

	customAiModelGrantsModel struct {
		*defaultAiModelGrantsModel
	}

	// AvailableModel 用户可用模型行 (模型/提供商/授权快照)
	AvailableModel struct {
		// 模型信息
		ModelId             uint64 `db:"model_id"`
		ModelCode           string `db:"model_code"`
		ModelName           string `db:"model_name"`
		ApiProtocol         string `db:"api_protocol"`
		ContextWindow       int64  `db:"context_window"`
		MaxOutputTokens     int64  `db:"max_output_tokens"`
		SupportFunctionCall int64  `db:"support_function_call"`
		SupportThinking     int64  `db:"support_thinking"`
		SupportVision       int64  `db:"support_vision"`
		SupportPrefixCache  int64  `db:"support_prefix_cache"`
		ServerTools         string `db:"server_tools"`
		// 提供商信息
		ProviderId   uint64 `db:"provider_id"`
		ProviderCode string `db:"provider_code"`
		ProviderName string `db:"provider_name"`
		Driver       string `db:"driver"`
		// 授权信息
		GrantId         uint64       `db:"grant_id"`
		GrantUuid       string       `db:"grant_uuid"`
		GrantSource     string       `db:"grant_source"` // subject_type: user-个人授权, role-角色授权
		TargetType      string       `db:"target_type"`  // model-指定模型, provider-模型组
		Priority        int64        `db:"priority"`
		QuotaTokens     int64        `db:"quota_tokens"`
		UsedTokens      int64        `db:"used_tokens"`
		RemainingTokens int64        `db:"remaining_tokens"` // -1 表示不限制
		IsAvailable     int64        `db:"is_available"`
		ResetPolicy     string       `db:"reset_policy"`
		ExpireTime      sql.NullTime `db:"expire_time"`
	}

	// PageGrantsParams 管理端授权分页查询参数, 字段为空/0 表示不过滤
	PageGrantsParams struct {
		SubjectType string
		SubjectUUID string
		TargetType  string
		TargetId    uint64
		Status      string
		Page        int
		PageSize    int
	}

	// GrantDetail 授权记录 + 主体/客体展示名称
	GrantDetail struct {
		Id            uint64       `db:"id"`
		Uuid          string       `db:"uuid"`
		SubjectType   string       `db:"subject_type"`
		SubjectUuid   string       `db:"subject_uuid"`
		TargetType    string       `db:"target_type"`
		TargetId      uint64       `db:"target_id"`
		QuotaTokens   int64        `db:"quota_tokens"`
		UsedTokens    int64        `db:"used_tokens"`
		ResetPolicy   string       `db:"reset_policy"`
		LastResetTime sql.NullTime `db:"last_reset_time"`
		ExpireTime    sql.NullTime `db:"expire_time"`
		Status        string       `db:"status"`
		CreatedBy     string       `db:"created_by"`
		CreateTime    time.Time    `db:"create_time"`
		UpdateTime    time.Time    `db:"update_time"`
		SubjectName   string       `db:"subject_name"` // 用户昵称 或 角色名称
		TargetName    string       `db:"target_name"`  // 模型名称 或 模型组名称
		TargetCode    string       `db:"target_code"`  // 模型code 或 模型组code
	}
)

// NewAiModelGrantsModel returns a model for the database table.
func NewAiModelGrantsModel(conn sqlx.SqlConn, op ...opts.Opt[modelx.ModelOpts]) AiModelGrantsModel {
	return &customAiModelGrantsModel{
		defaultAiModelGrantsModel: newAiModelGrantsModel(conn, op...),
	}
}

func (m *customAiModelGrantsModel) FindAvailableModels(ctx context.Context, session sqlx.Session, userUUID string, roleUUIDs []string) ([]*AvailableModel, error) {
	statement, args := m.buildAvailableModelsSQL(userUUID, roleUUIDs, "")

	var resp []*AvailableModel
	var err error
	if session != nil {
		err = session.QueryRowsCtx(ctx, &resp, statement, args...)
	} else {
		err = m.conn.QueryRowsCtx(ctx, &resp, statement, args...)
	}
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (m *customAiModelGrantsModel) FindAvailableModelByCode(ctx context.Context, session sqlx.Session, userUUID string, roleUUIDs []string, modelCode string) (*AvailableModel, error) {
	statement, args := m.buildAvailableModelsSQL(userUUID, roleUUIDs, modelCode)

	var resp AvailableModel
	var err error
	if session != nil {
		err = session.QueryRowCtx(ctx, &resp, statement, args...)
	} else {
		err = m.conn.QueryRowCtx(ctx, &resp, statement, args...)
	}
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *customAiModelGrantsModel) IncrUsedTokens(ctx context.Context, session sqlx.Session, grantId uint64, tokens int64) (bool, error) {
	statement := "UPDATE ai_model_grants SET used_tokens = used_tokens + ? WHERE id = ? AND status = '1' AND (quota_tokens = -1 OR used_tokens + ? <= quota_tokens)"

	var result sql.Result
	var err error
	if session != nil {
		result, err = session.ExecCtx(ctx, statement, tokens, grantId, tokens)
	} else {
		result, err = m.conn.ExecCtx(ctx, statement, tokens, grantId, tokens)
	}
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows == 1, nil
}

func (m *customAiModelGrantsModel) PageGrantDetails(ctx context.Context, session sqlx.Session, params *PageGrantsParams) ([]*GrantDetail, int64, error) {
	where, args := buildGrantsWhere(params)

	statement := fmt.Sprintf(`SELECT
	g.*,
	COALESCE(CASE g.subject_type
		WHEN 'user' THEN (SELECT u.nickname FROM manage_user u WHERE u.uuid = g.subject_uuid)
		WHEN 'role' THEN (SELECT r.name FROM manage_role r WHERE r.uuid = g.subject_uuid)
	END, '') AS subject_name,
	COALESCE(CASE g.target_type
		WHEN 'model' THEN (SELECT mm.name FROM ai_models mm WHERE mm.id = g.target_id)
		WHEN 'provider' THEN (SELECT p.name FROM ai_providers p WHERE p.id = g.target_id)
	END, '') AS target_name,
	COALESCE(CASE g.target_type
		WHEN 'model' THEN (SELECT mm.code FROM ai_models mm WHERE mm.id = g.target_id)
		WHEN 'provider' THEN (SELECT p.code FROM ai_providers p WHERE p.id = g.target_id)
	END, '') AS target_code
FROM ai_model_grants g
WHERE %s
ORDER BY g.id DESC
LIMIT ? OFFSET ?`, where)

	page, pageSize := params.Page, params.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	args = append(args, pageSize, (page-1)*pageSize)

	var resp []*GrantDetail
	var err error
	if session != nil {
		err = session.QueryRowsCtx(ctx, &resp, statement, args...)
	} else {
		err = m.conn.QueryRowsCtx(ctx, &resp, statement, args...)
	}
	if err != nil {
		return nil, 0, err
	}

	totalStatement := "SELECT count(*) FROM ai_model_grants g WHERE " + where
	var total int64
	if session != nil {
		err = session.QueryRowCtx(ctx, &total, totalStatement, args[:len(args)-2]...)
	} else {
		err = m.conn.QueryRowCtx(ctx, &total, totalStatement, args[:len(args)-2]...)
	}
	if err != nil {
		return nil, 0, err
	}

	return resp, total, nil
}

// buildAvailableModelsSQL 构造 5.1 可用模型查询 (含优先级去重).
// modelCode 为空时返回全部可用模型, 否则仅返回该模型的去重记录.
// 时间比较使用 CURRENT_TIMESTAMP (兼容 MySQL/PostgreSQL/SQLite), 额度比较使用 CASE 代替 GREATEST.
func (m *customAiModelGrantsModel) buildAvailableModelsSQL(userUUID string, roleUUIDs []string, modelCode string) (string, []any) {
	// 授权主体过滤: 个人授权必查, 角色授权仅在角色列表非空时加入
	subjectFilter := "g.subject_type = 'user' AND g.subject_uuid = ?"
	args := []any{userUUID}
	if len(roleUUIDs) > 0 {
		in := strings.TrimRight(strings.Repeat("?,", len(roleUUIDs)), ",")
		subjectFilter = fmt.Sprintf("(g.subject_type = 'user' AND g.subject_uuid = ? OR g.subject_type = 'role' AND g.subject_uuid IN (%s))", in)
		roleArgs := make([]any, len(roleUUIDs))
		for i, roleUUID := range roleUUIDs {
			roleArgs[i] = roleUUID
		}
		args = append(args, roleArgs...)
	}

	modelFilter := ""
	if modelCode != "" {
		modelFilter = "AND m.code = ?"
		args = append(args, modelCode)
	}

	ranked := fmt.Sprintf(`SELECT
	m.id AS model_id,
	m.code AS model_code,
	m.name AS model_name,
	m.api_protocol,
	m.context_window,
	m.max_output_tokens,
	m.support_function_call,
	m.support_thinking,
	m.support_vision,
	m.support_prefix_cache,
	m.server_tools,
	p.id AS provider_id,
	p.code AS provider_code,
	p.name AS provider_name,
	p.driver,
	g.id AS grant_id,
	g.uuid AS grant_uuid,
	g.subject_type AS grant_source,
	g.target_type,
	g.quota_tokens,
	g.used_tokens,
	g.reset_policy,
	g.expire_time,
	CASE
		WHEN g.subject_type = 'user' AND g.target_type = 'model'    THEN 1
		WHEN g.subject_type = 'user' AND g.target_type = 'provider' THEN 2
		WHEN g.subject_type = 'role' AND g.target_type = 'model'    THEN 3
		WHEN g.subject_type = 'role' AND g.target_type = 'provider' THEN 4
	END AS priority,
	CASE
		WHEN g.quota_tokens = -1 THEN 9223372036854775807
		ELSE CASE WHEN g.quota_tokens - g.used_tokens > 0 THEN g.quota_tokens - g.used_tokens ELSE 0 END
	END AS remaining_weight,
	CASE WHEN g.quota_tokens = -1 THEN -1
		ELSE CASE WHEN g.quota_tokens - g.used_tokens > 0 THEN g.quota_tokens - g.used_tokens ELSE 0 END
	END AS remaining_tokens,
	CASE WHEN g.quota_tokens = -1 OR g.used_tokens < g.quota_tokens THEN 1 ELSE 0 END AS is_available
FROM ai_models m
INNER JOIN ai_providers p
	ON m.provider_id = p.id AND p.status = 1
INNER JOIN ai_model_grants g
	ON g.status = '1'
	AND (g.expire_time IS NULL OR g.expire_time > CURRENT_TIMESTAMP)
	AND (%s)
	AND (
		(g.target_type = 'model' AND g.target_id = m.id)
		OR
		(g.target_type = 'provider' AND g.target_id = p.id)
	)
WHERE m.status = 1
%s`, subjectFilter, modelFilter)

	statement := fmt.Sprintf(`WITH ranked_grants AS (%s),
deduplicated AS (
	SELECT *, ROW_NUMBER() OVER (
		PARTITION BY model_id
		ORDER BY priority ASC, remaining_weight DESC
	) AS rn
	FROM ranked_grants
)
SELECT * FROM deduplicated WHERE rn = 1
ORDER BY provider_id ASC, model_id ASC`, ranked)

	if modelCode != "" {
		statement += " LIMIT 1"
	}

	return statement, args
}

// buildGrantsWhere 构造管理端授权列表的过滤条件 (全部参数化, 防 SQL 注入)
func buildGrantsWhere(params *PageGrantsParams) (string, []any) {
	var where []string
	var args []any
	if params.SubjectType != "" {
		where = append(where, "g.subject_type = ?")
		args = append(args, params.SubjectType)
	}
	if params.SubjectUUID != "" {
		where = append(where, "g.subject_uuid = ?")
		args = append(args, params.SubjectUUID)
	}
	if params.TargetType != "" {
		where = append(where, "g.target_type = ?")
		args = append(args, params.TargetType)
	}
	if params.TargetId > 0 {
		where = append(where, "g.target_id = ?")
		args = append(args, params.TargetId)
	}
	if params.Status != "" {
		where = append(where, "g.status = ?")
		args = append(args, params.Status)
	}
	if len(where) == 0 {
		return "1=1", nil
	}
	return strings.Join(where, " AND "), args
}
