package ai

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jzero-io/jzero/core/status"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_agents"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type CreateAgent struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewCreateAgent(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *CreateAgent {
	return &CreateAgent{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *CreateAgent) CreateAgent(req *types.AgentCreateRequest) (resp *types.AgentCreateResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 参数校验: name/systemPrompt 非空
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.SystemPrompt) == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "name 和 systemPrompt 不能为空")
	}

	// 默认模型校验: 须为当前用户可用模型 (非空时)
	if req.DefaultModelCode != "" {
		if err = checkAgentModelAvailable(l.ctx, l.svcCtx, authInfo.Uuid, authInfo.RoleUuids, req.DefaultModelCode); err != nil {
			return nil, err
		}
	}

	// 落库: uuid 服务端生成, user_uuid 取当前用户
	agent, err := l.svcCtx.AgentManager.CreateAgent(l.ctx, &ai_agents.AiAgents{
		Uuid:             uuid.NewString(),
		UserUuid:         authInfo.Uuid,
		Name:             req.Name,
		Description:      req.Description,
		SystemPrompt:     req.SystemPrompt,
		Icon:             req.Icon,
		DefaultModelCode: req.DefaultModelCode,
		Status:           1,
	})
	if err != nil {
		return nil, status.ErrorMessage(errcodes.AiInternalErrorCode, "创建智能体失败")
	}

	resp = &types.AgentCreateResponse{}
	fillAgentRecord(&resp.AiAgentRecord, agent, nil)
	return resp, nil
}
