package domain

import "errors"

var (
	ErrNotFound          = errors.New("记录不存在")
	ErrInvalid           = errors.New("输入不合法")
	ErrConflict          = errors.New("状态或资源冲突")
	ErrForbidden         = errors.New("当前操作者无权执行该操作")
	ErrIdempotencyReuse  = errors.New("幂等键已用于不同请求")
	ErrLeaseLost         = errors.New("执行租约已失效")
	ErrUnsupportedSchema = errors.New("数据文件版本高于程序支持范围")
)

type FieldError struct {
	Field   string
	Message string
}

func (e FieldError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return e.Field + "：" + e.Message
}
func Invalid(field, message string) error {
	return errors.Join(ErrInvalid, FieldError{Field: field, Message: message})
}
