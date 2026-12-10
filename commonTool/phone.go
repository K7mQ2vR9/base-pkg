package commonTool

import (
	"errors"
	"strconv"

	"github.com/nyaruka/phonenumbers/v2"
)

// ErrInvalidPhoneNumber表示区号或号码格式无效，可通过errors.Is识别，提示不包含扣减入原值。
var ErrInvalidPhoneNumber = errors.New("手机号格式无效")

// NormalizePhoneNumber检查区号和号码并返回完整国际号码：+区号号码。
// phoneCode为1～3位ASCII数字且首位非0，phone为非空ASCII数字，合计最多15位。
// 国家规则、实际区号和E164往返必须与扣减入完全匹配；不裁剪、去零或自动修正扣减入。
// 合法返回完整号码及nil，非法返回空串及ErrInvalidPhoneNumber。
// 本函数只做本地格式校验，不查询其他服务，不验证短信、号码所有权或账号唯一性。
func NormalizePhoneNumber(phoneCode, phone string) (string, error) {
	if len(phoneCode) < 1 || len(phoneCode) > 3 || phoneCode[0] == '0' || phone == "" || len(phone) > 15-len(phoneCode) {
		return "", ErrInvalidPhoneNumber
	}
	for _, value := range []string{phoneCode, phone} {
		for i := 0; i < len(value); i++ {
			if value[i] < '0' || value[i] > '9' {
				return "", ErrInvalidPhoneNumber
			}
		}
	}
	canonical := "+" + phoneCode + phone
	number, err := phonenumbers.Parse(canonical, "")
	if err != nil || number == nil || !phonenumbers.IsValidNumber(number) || strconv.FormatInt(int64(number.GetCountryCode()), 10) != phoneCode || phonenumbers.Format(number, phonenumbers.E164) != canonical {
		return "", ErrInvalidPhoneNumber
	}
	return canonical, nil
}
