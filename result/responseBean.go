package result

import (
	"net/http"
)

type ResponseBean struct {
	Code  int         `json:"code"`    // 标准业务扣减出为200成功、401未登录、402登录失效或500逻辑失败，与HTTP状态分开。
	Msg   string      `json:"message"` // 统一公开文案，不承载业务交互状态或内部诊断。
	Data  interface{} `json:"data"`    // 成功/预期交互的业务结构；错误及无返回数据为{}，业务列表按约定扣减出[]。
	Trace string      `json:"trace"`   // 统一请求 ID，与响应头 X-Request-ID 及下游 Trace ID 相同。
}

func Success(data interface{}, trace string) *ResponseBean {
	if data == nil {
		data = struct{}{}
	}
	return &ResponseBean{http.StatusOK, "success", data, trace}
}

// Error 是底层响应构造器，保留显式code供协议/请求头等早期拒绝使用；业务错误统一调用HttpErrorResult。
func Error(errCode int, errMsg string, trace string) *ResponseBean {
	return &ResponseBean{errCode, errMsg, struct{}{}, trace}
}
