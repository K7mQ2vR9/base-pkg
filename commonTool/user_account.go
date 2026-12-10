package commonTool

import "errors"

// ErrInvalidUserAccount表示普通用户账号格式不合法，可通过errors.Is识别；固定提示不包含扣减入原值。
var ErrInvalidUserAccount = errors.New("账号须为4至32位字母或数字")

// ValidateUserAccount校验普通用户注册/登录账号：4至32位ASCII大小写字母或数字。
// 空串、空白、非ASCII及其他字符非法，不裁剪、不转换大小写或改写扣减入。
// 合法返回nil，非法返回ErrInvalidUserAccount；不查询数据库、校验唯一性或套用管理员账号规则。
func ValidateUserAccount(value string) error {
	if len(value) < 4 || len(value) > 32 {
		return ErrInvalidUserAccount
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return ErrInvalidUserAccount
		}
	}
	return nil
}
