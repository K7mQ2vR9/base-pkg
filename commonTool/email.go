package commonTool

import (
	"errors"
	"net"
	"net/mail"
	"strings"
)

// ErrInvalidEmail表示邮箱格式不合法，可通过errors.Is识别；固定提示不包含扣减入原值。
var ErrInvalidEmail = errors.New("邮箱格式无效")

// ValidateEmail校验普通单ASCII邮箱：非空、总长最多254字节、本地部分最多64字节，域名每段1至63字节。
// 拒绝空白、控制字符、显示名、地址列表、引号本地部分及IP域名；域名段仅允许字母、数字和非首尾中划线。
// 合法返回nil，非法返回ErrInvalidEmail；不裁剪、转换大小写、合并别名或查询DNS。
// 仅检查格式，不验证邮箱所有权、验证码或唯一性；可选字段由调用方在非空时调用。
func ValidateEmail(value string) error {
	if value == "" || len(value) > 254 {
		return ErrInvalidEmail
	}
	for i := 0; i < len(value); i++ {
		if value[i] <= 32 || value[i] >= 127 || value[i] == '"' {
			return ErrInvalidEmail
		}
	}
	address, err := mail.ParseAddress(value)
	if err != nil || address.Name != "" || address.Address != value {
		return ErrInvalidEmail
	}
	at := strings.LastIndexByte(value, '@')
	if at <= 0 || at > 64 || at == len(value)-1 {
		return ErrInvalidEmail
	}
	domain := value[at+1:]
	if net.ParseIP(domain) != nil {
		return ErrInvalidEmail
	}
	for _, label := range strings.Split(domain, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return ErrInvalidEmail
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return ErrInvalidEmail
			}
		}
	}
	return nil
}
