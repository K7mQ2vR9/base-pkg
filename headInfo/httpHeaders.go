package headInfo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/K7mQ2vR9/base-pkg/consts"
	"google.golang.org/grpc/metadata"
)

// ErrInvalidHTTPHeaders 表示已知单值HTTP头结构、来源枚举、业务文本、站点编码或设备ID非法。
// 可用 errors.Is 判断；错误仅包含固定字段名与规则，不回显令牌或其他原始值。
var ErrInvalidHTTPHeaders = errors.New("invalid single-value HTTP headers")

// singleHTTPHeaders 是 API 实际读取的单值业务头，与 RPC 字段及允许多值的标准头分别管理。
// X-Forwarded-For、Trace 头及客户端不能决定的 UID/IP 不在此集合内。
var singleHTTPHeaders = [...]string{
	consts.HeaderToken, consts.Version, consts.Source, consts.Business, consts.BusinessCode,
	consts.ContentLanguage, consts.Timezone, consts.DeviceId, "Origin", "User-Agent",
}

// NormalizeHTTPHeaders 校验已知单值头，成功时返回独立副本并规范化这些头的大小写，供 Header.Get 一致读取。
// 可选头缺失或单个空值允许；空列表及重复值（即使相同）拒绝，大小写别名合并计数。
// 非空business-code必须恰好8位ASCII数字，原值不裁剪；白名单和GET请求也不豁免格式。
// 非空device-id必须为实际UTF-8且最多64个Unicode字符，不新增设备ID必填条件或截断原值。
// 非空source仅允许PC/H5/IOS/Android，严格区分大小写，不裁剪、不自动转换或补默认值。
// business统一校验实际UTF-8及最多50个Unicode字符，缺失/单个空值允许。
// 原请求头、值与未知多值头保持不变，不拆分逗号文本，不改变可信代理链或 Trace 校验规则。
func NormalizeHTTPHeaders(headers http.Header) (http.Header, error) {
	normalized := headers.Clone()
	for _, name := range singleHTTPHeaders {
		var originalKey, value string
		present := false
		for key, values := range headers {
			if !strings.EqualFold(key, name) {
				continue
			}
			// 大小写别名也视为重复头，别名中的空列表不能被另一项的值掩盖。
			if present || len(values) != 1 {
				return nil, fmt.Errorf("HTTP header %s must contain exactly one value: %w", name, ErrInvalidHTTPHeaders)
			}
			present, originalKey, value = true, key, values[0]
		}
		if !present {
			continue
		}
		if name == consts.Source && value != "" && !IsValidSource(value) {
			return nil, fmt.Errorf("HTTP header %s must be PC, H5, IOS or Android: %w", name, ErrInvalidHTTPHeaders)
		}
		if name == consts.Business && !isValidBusiness(value) {
			return nil, fmt.Errorf("HTTP header %s must be valid UTF-8 with at most %d characters: %w", name, businessMaxLength, ErrInvalidHTTPHeaders)
		}
		if name == consts.BusinessCode && value != "" && !IsValidBusinessCode(value) {
			return nil, fmt.Errorf("HTTP header %s must contain exactly %d ASCII digits: %w", name, BusinessCodeLength, ErrInvalidHTTPHeaders)
		}
		if name == consts.DeviceId && value != "" && !IsValidDeviceID(value) {
			return nil, fmt.Errorf("HTTP header %s must be valid UTF-8 with at most %d characters: %w", name, DeviceIDMaxLength, ErrInvalidHTTPHeaders)
		}
		delete(normalized, originalKey)
		normalized.Set(name, value)
	}
	return normalized, nil
}

// ContextWithRequestLanguage 将 HTTP 请求唯一的 Content-Language 提前写入出站 metadata 副本。
// 应在 NormalizeHTTPHeaders 成功后调用，供正文、并发及解密等前置错误通过 GetContentLanguage 读取。
// 错误响应也可调用：缺失、重复、大小写别名或无值列表写入空语言，不任选一个值或沿用旧语言。
// 仅裁剪原 Head 读取规则中的首尾空格，不猜测语言、不修改请求、其他 metadata、Trace 或取消/截止时间。
// 本函数只选择语言，不能替代完整的请求头校验；r 必须非 nil。
func ContextWithRequestLanguage(r *http.Request) context.Context {
	locale := ""
	present := false
	for key, values := range r.Header {
		if !strings.EqualFold(key, consts.ContentLanguage) {
			continue
		}
		if present || len(values) != 1 {
			locale = ""
			break
		}
		present = true
		locale = strings.Trim(values[0], " ")
	}
	md, _ := metadata.FromOutgoingContext(r.Context())
	md = md.Copy()
	md.Set(consts.ContentLanguage, locale)
	return metadata.NewOutgoingContext(r.Context(), md)
}
