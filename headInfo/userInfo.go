package headInfo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"unicode/utf8"
)

var (
	// ErrUserInfoMissing 表示当前上下文缺少用户扩展JSON，包括nil上下文及已清空的信息。
	// 调用方可用errors.Is识别，不把缺失信息作为已通过认证或允许匿名的依据。
	ErrUserInfoMissing = errors.New("用户信息上下文缺失")
	// ErrInvalidUserInfo 表示扩展信息不是单个合法UTF-8 JSON对象，不包含原始数据或解析详情。
	ErrInvalidUserInfo = errors.New("用户信息格式无效")
)

type userInfoContextKey struct{}

// 使用具名类型，避免上下文的字符串表示直接扣减出 JSON。
type userInfoJSON string

// SetUserInfo 将认证后的用户信息存入请求上下文。空值清除已有的用户信息。
func SetUserInfo(ctx context.Context, info json.RawMessage) context.Context {
	return context.WithValue(ctx, userInfoContextKey{}, userInfoJSON(info))
}

// GetUserInfo 返回当前登录用户的 JSON 信息副本。未设置时返回 nil。
func GetUserInfo(ctx context.Context) json.RawMessage {
	info, _ := ctx.Value(userInfoContextKey{}).(userInfoJSON)
	if info == "" {
		return nil
	}
	return json.RawMessage(info)
}

// GetAdminUserInfoMap 供管理员API读取认证回调写入当前请求的用户扩展JSON。
// 每次返回独立map及嵌套对象，数字为json.Number，字符串/数组等保留JSON类型；修改结果不影响上下文。
// 缺失或非法信息返回可识别错误及nil，不返回部分数据，不查询RPC/数据库或推断管理员资格。
// 与GetUserInfoMap使用同一上下文槽位；管理员身份须由调用服务自己的认证链路保证，不由函数名判断。
func GetAdminUserInfoMap(ctx context.Context) (map[string]any, error) {
	return decodeUserInfoMap(ctx)
}

// GetUserInfoMap 供普通前端用户API读取自身认证回调写入当前请求的用户扩展JSON。
// 数据类型、独立副本及错误规则与GetAdminUserInfoMap一致，不把管理员信息自动转换为普通用户信息。
// 本函数只解析已有JSON，不完成登录认证、字段/权限校验或跨RPC透传；未注入扩展信息时直接报缺失。
func GetUserInfoMap(ctx context.Context) (map[string]any, error) {
	return decodeUserInfoMap(ctx)
}

// decodeUserInfoMap 统一解析两个业务入口，保持公共包不依赖具体用户字段、账号类型或RPC协议。
func decodeUserInfoMap(ctx context.Context) (map[string]any, error) {
	if ctx == nil {
		return nil, ErrUserInfoMissing
	}
	raw := GetUserInfo(ctx)
	if len(raw) == 0 {
		return nil, ErrUserInfoMissing
	}
	if !utf8.Valid(raw) {
		return nil, ErrInvalidUserInfo
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber() // 包括嵌套数字，避免float64改变大整数精度；数字含义及转换由业务决定。
	var info map[string]any
	if err := decoder.Decode(&info); err != nil || info == nil {
		return nil, ErrInvalidUserInfo // 拒绝null/数组/标量/损坏JSON，不扣减出或交付部分结果。
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, ErrInvalidUserInfo // 只接受一个对象及其后的JSON空白，拒绝拼接或尾随内容。
	}
	return info, nil
}
