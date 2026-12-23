package errcodes

import "github.com/jzero-io/jzero/core/status"

// AI 模型管理模块错误码, 数值对齐接口定义文档附录 C 的 HTTP 状态码语义:
// 统一响应体内通过 code 字段承载错误类别 (详见附录 C)
const (
	// AiBadRequestCode 参数校验失败 (缺失/枚举非法/额度非法/driver+protocol 组合非法等)
	AiBadRequestCode = 40000
	// AiForbiddenCode 非管理员访问后台接口
	AiForbiddenCode = 40300
	// AiNotFoundCode 资源不存在 (模型组/模型/授权/主体)
	AiNotFoundCode = 40400
	// AiConflictCode 业务冲突 (code 重复、授权唯一键冲突、模型组下仍有模型)
	AiConflictCode = 40900
	// AiQuotaExceededCode 运行时调用配额超限
	AiQuotaExceededCode = 42900
	// AiInternalErrorCode 服务器内部错误 (厂商实例化失败、数据库异常等)
	AiInternalErrorCode = 50000
)

func init() {
	status.Register(AiBadRequestCode)
	status.Register(AiForbiddenCode)
	status.Register(AiNotFoundCode)
	status.Register(AiConflictCode)
	status.Register(AiQuotaExceededCode)
	status.Register(AiInternalErrorCode)
}
