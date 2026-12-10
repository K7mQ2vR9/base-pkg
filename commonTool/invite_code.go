package commonTool

import "errors"

// ErrInvalidInviteCode表示邀请码格式不合法，可通过errors.Is识别；提示不包含扣减入原值。
var ErrInvalidInviteCode = errors.New("邀请码须为10位ASCII数字")

// ValidateInviteCode只校验固定10位ASCII数字，不裁剪、转换或重写原值，保留前导零。
// 空串同样非法；可选参数由调用方在非空时调用。合法返回nil，非法返回ErrInvalidInviteCode。
// 不查询数据库，不代表邀请码存在、所属站点正确或邀请人具有推广资格。
func ValidateInviteCode(value string) error {
	if len(value) != 10 {
		return ErrInvalidInviteCode
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return ErrInvalidInviteCode
		}
	}
	return nil
}
