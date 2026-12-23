package utils

import (
	"context"

	"github.com/jzero-io/jzero-admin/core-engine/helper/auth"
	"github.com/jzero-io/jzero/core/stores/condition"

	"github.com/jzero-io/jzero-admin/server/internal/model/manage_role"
)

// DefaultAdminRoleCodes 管理员角色标识:
// admin-需求文档约定的管理员角色码, R_SUPER-系统内置超级管理员角色码
var DefaultAdminRoleCodes = []string{"admin", "R_SUPER"}

// Permission 用户权限工具 (依赖数据库模型, 由 ServiceContext 注入).
// 统一提供当前登录用户身份解析与管理员角色校验, 供各 logic 使用
type Permission struct {
	roleModel      manage_role.ManageRoleModel
	adminRoleCodes []string
}

// NewPermission 创建用户权限工具, adminRoleCodes 为空时使用 DefaultAdminRoleCodes
func NewPermission(roleModel manage_role.ManageRoleModel, adminRoleCodes []string) *Permission {
	if len(adminRoleCodes) == 0 {
		adminRoleCodes = DefaultAdminRoleCodes
	}
	return &Permission{
		roleModel:      roleModel,
		adminRoleCodes: adminRoleCodes,
	}
}

// Current 获取当前登录用户信息 (JWT: uuid/username/role_uuids)
func (p *Permission) Current(ctx context.Context) (auth.Auth, error) {
	return auth.Info(ctx)
}

// IsAdmin 校验当前登录用户的角色列表中是否存在管理员角色 (manage_role.code 命中 adminRoleCodes)
func (p *Permission) IsAdmin(ctx context.Context) (bool, error) {
	authInfo, err := auth.Info(ctx)
	if err != nil {
		return false, err
	}
	if len(authInfo.RoleUuids) == 0 {
		return false, nil
	}
	roles, err := p.roleModel.FindByCondition(ctx, nil, condition.NewChain().
		In(manage_role.Uuid, authInfo.RoleUuids).
		Build()...)
	if err != nil {
		return false, err
	}
	for _, role := range roles {
		for _, code := range p.adminRoleCodes {
			if role.Code == code {
				return true, nil
			}
		}
	}
	return false, nil
}
