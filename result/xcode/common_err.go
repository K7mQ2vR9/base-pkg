package xcode

import (
	"errors"
	"fmt"
	"net/http"

	"google.golang.org/grpc/status"
)

var (
	// UserNotFound 明确标记未登录，统一HTTP响应保留code401；公开原文与本地词典key精确匹配。
	UserNotFound = loginStateError{XCode: New(http.StatusUnauthorized, "User not login.")}
	// TokenInvalid 明确表示请求登录态凭据无效/过期/撤销，HTTP统一响应保留业务code402。
	TokenInvalid             = loginStateError{XCode: New(http.StatusPaymentRequired, "Token invalid.")}
	TokenPermissionDenied    = New(http.StatusMethodNotAllowed, "No permission")
	StatusServiceUnavailable = New(http.StatusServiceUnavailable, "Status service unavailable")
)

// loginStateError 只标记明确的请求登录态错误；普通RPC Unauthenticated及同码业务错误不自动获得此标记。
type loginStateError struct{ XCode }

func (e loginStateError) loginStateCode() int { return e.XCode.Code() }

// GRPCStatus 沿用业务码传扣减规则，登录态标记只在当前错误链内生效，不修改原生RPC状态定义。
func (e loginStateError) GRPCStatus() *status.Status { return ToGRPCStatus(e) }

// LoginStateCode 沿错误链读取显式登录态标记，仅返回401或402；不通过错误文本判断，也不改变RPC内部分类。
func LoginStateCode(err error) (int, bool) {
	var state interface {
		error
		loginStateCode() int
	}
	if errors.As(err, &state) && !nilRPCError(state) {
		code := state.loginStateCode()
		return code, code == http.StatusUnauthorized || code == http.StatusPaymentRequired
	}
	return 0, false
}

func TokenPermissionDeniedWithMsg(msg string) error {
	return New(http.StatusMethodNotAllowed, fmt.Sprintf("无权限: %s", msg))
}

// TokenNotLoginWithMsg 用允许公开的文案创建显式未登录标记，供HTTP统一错误出口返回401。
func TokenNotLoginWithMsg(msg string) error {
	return loginStateError{XCode: New(http.StatusUnauthorized, msg)}
}

// TokenInvalidWithMsg 用允许公开的文案创建显式登录失效标记；不能用于服务故障或普通业务验证失败。
func TokenInvalidWithMsg(msg string) error {
	return loginStateError{XCode: New(http.StatusPaymentRequired, msg)}
}

// TokenSpecial 保留显式登录态标记及底层错误链，未知回调故障不降级为Token失效。
// 服务、取消/超时或权限错误交统一HTTP错误出口处理，不能据此让前端清除实际会话。
func TokenSpecial(err error) error {
	if _, ok := LoginStateCode(err); ok {
		return err
	}
	if ok, codeErr := IsSpecialCodeError(err); ok && codeErr != nil {
		return err
	}
	return FromGRPCError(err)
}

func NewNotifyError(err error) error {
	return NewSpecialError(err, http.StatusGone)
}

func NewSpecialError(err error, code int) error {
	return &SpecialCodeError{
		Err:  err,
		code: code,
	}
}

// SpecialCodeError 需要特殊通知的error
type SpecialCodeError struct {
	Err  error // 底层包装的 error
	code int   // 状态码
}

func IsSpecialNotifyError(err error) bool {
	return errors.Is(err, specialNotifyErr)
}

func IsSpecialCodeError(err error) (ok bool, finalErr *SpecialCodeError) {
	if errors.As(err, &finalErr) && finalErr != nil {
		return true, finalErr
	}

	return false, nil
}

var specialNotifyErr = &SpecialCodeError{code: http.StatusGone}

func (e SpecialCodeError) Error() string {
	if e.Err == nil {
		return e.Message()
	}
	return e.Err.Error()
}

// Unwrap 支持错误链解包
func (e *SpecialCodeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func (e SpecialCodeError) Code() int {
	return e.code
}

func (e SpecialCodeError) Message() string {
	return "Request failed."
}

// GRPCStatus 传递特殊业务码和通用公开文案，底层诊断保留在本地错误链。
func (e SpecialCodeError) GRPCStatus() *status.Status {
	return ToGRPCStatus(e)
}

func (e SpecialCodeError) Details() []interface{} {
	return nil
}

// Is 自定义 errors.Is 匹配规则
// 场景：允许按错误码（Code）进行等价比对，忽略动态变化的 Message 或底层 Err
func (e *SpecialCodeError) Is(target error) bool {
	other, ok := target.(*SpecialCodeError)
	return ok && e != nil && other != nil && e.code == other.code
}

// As 自定义 errors.As 行为（可选）
// 如果需要对目标指针进行特殊赋值或校验时实现；否则 Go 标准库默认会通过反射匹配指针类型
func (e *SpecialCodeError) As(target any) bool {
	t, ok := target.(**SpecialCodeError)
	if !ok {
		return false
	}
	*t = e
	return true
}
