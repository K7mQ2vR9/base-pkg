package result

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"

	"github.com/K7mQ2vR9/base-pkg/aesGCM"
	"github.com/K7mQ2vR9/base-pkg/headInfo"
	"github.com/K7mQ2vR9/base-pkg/language"
	"github.com/K7mQ2vR9/base-pkg/result/xcode"

	"github.com/zeromicro/go-zero/core/logc"
)

// plainErrorType 标识API直接用标准errors.New创建的公开提示；不按类型名称字符串猜测第三方错误。
// 只公开直接提示，不展开包装错误或RPC/驱动诊断，分类错误继续采用原有公开文案规则。
var plainErrorType = reflect.TypeOf(errors.New(""))

// interfaceToBytes 保留 AES 的既有明文协议：string/[]byte 使用原始字节，其他类型编码为 JSON。
func interfaceToBytes(data interface{}) ([]byte, error) {
	switch v := data.(type) {
	case string:
		return []byte(v), nil
	case []byte:
		return v, nil
	default:
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal data: %w", err)
		}
		return jsonBytes, nil
	}
}

// HttpSuccessResult 按进程级配置开关加密响应，序列化或加密失败时返回统一错误。
// 完整编码成功后才提交响应，失败固定 HTTP 200/code500，不使用编码错误携带的业务码。
func HttpSuccessResult(ctx context.Context, w http.ResponseWriter, resp interface{}) {
	resp = language.SwitchLanguage(resp, headInfo.GetContentLanguage(ctx))

	if cipher := aesGCM.ConfiguredCipher(); cipher != nil {
		respByte, err := interfaceToBytes(resp)
		if err != nil {
			writeInternalResponseError(ctx, w, fmt.Errorf("serialize AES response: %w", err))
			return
		}
		encrypted, err := cipher.Encrypt(respByte)
		if err != nil {
			writeInternalResponseError(ctx, w, fmt.Errorf("encrypt AES response: %w", err))
			return
		}
		resp = map[string]string{"aes_data": encrypted}
	}

	success := Success(resp, headInfo.GetTrace(ctx))
	writeJSONResponse(ctx, w, http.StatusOK, success)
}

// HttpSuccessResultNotAes 强制扣减出普通成功 JSON，仍自动翻译 data 中匹配的值。
// 编码失败时扣减出统一内部错误；写入失败只记录日志，不追加或重发正文。
func HttpSuccessResultNotAes(ctx context.Context, w http.ResponseWriter, resp interface{}) {
	resp = language.SwitchLanguage(resp, headInfo.GetContentLanguage(ctx))
	success := Success(resp, headInfo.GetTrace(ctx))
	writeJSONResponse(ctx, w, http.StatusOK, success)
}

// HttpErrorResult 是统一错误出口：HTTP200，显式未登录/登录失效保留401/402，其余失败code500、data={}。
// 预期业务交互须由业务返回结构经HttpSuccessResult扣减出；完整编码后写入，写入失败不重发。
func HttpErrorResult(ctx context.Context, w http.ResponseWriter, err error) {
	statusCode, body := HttpErrorResponse(ctx, err)
	writeJSONResponse(ctx, w, statusCode, body)
}

// HttpErrorResponse 为统一扣减出及框架错误处理器构建同一响应，API直接errors.New的文本作为message。
// RPC及包装/分类错误沿用安全公开规则，普通提示仍可按当前语言翻译。
// 只记录分类和安全文案，不转储可能含SQL、凭据或Token的底层错误；不影响RPC自身传扣减状态。
func HttpErrorResponse(ctx context.Context, err error) (int, any) {
	code, message, logDetail := publicErrorDetails(err)
	if logDetail && err != nil {
		logc.Errorf(ctx, "HTTP request failed: code=%d message=%s", code, message)
	}
	message = language.TranslateMessage(message, headInfo.GetContentLanguage(ctx))
	return http.StatusOK, Error(code, message, headInfo.GetTrace(ctx))
}

func publicErrorDetails(err error) (int, string, bool) {
	fallback := http.StatusText(http.StatusInternalServerError)
	// 已识别的请求取消/超时不能因错误链内曾包含登录态标记而错误清理前端会话。
	if errors.Is(err, context.Canceled) {
		return http.StatusInternalServerError, context.Canceled.Error(), true
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return http.StatusInternalServerError, context.DeadlineExceeded.Error(), true
	}
	if reflect.TypeOf(err) == plainErrorType {
		if value := reflect.ValueOf(err); value.Kind() == reflect.Pointer && value.IsNil() {
			return http.StatusInternalServerError, fallback, true
		}
		// API主动创建的提示就是前端message，不再用通用Internal Server Error覆盖；不另造错误协议。
		return http.StatusInternalServerError, err.Error(), false
	}
	var coded xcode.XCode
	if !errors.As(err, &coded) {
		// FromGRPCError保留取消/超时及原始错误链，公开文案继续采用公共脱敏规则。
		mapped := xcode.FromGRPCError(err)
		if !errors.As(mapped, &coded) {
			return http.StatusInternalServerError, fallback, true
		}
	}
	if coded == nil {
		return http.StatusInternalServerError, fallback, true
	}
	if value := reflect.ValueOf(coded); value.Kind() == reflect.Pointer && value.IsNil() {
		return http.StatusInternalServerError, fallback, true
	}

	code := coded.Code()
	if authCode, ok := xcode.LoginStateCode(err); ok && authCode == code {
		return authCode, coded.Message(), false
	}
	if code >= 500 && code <= 599 {
		if message := http.StatusText(code); message != "" {
			return http.StatusInternalServerError, message, true
		}
		return http.StatusInternalServerError, fallback, true
	}
	switch coded.(type) {
	case xcode.SpecialCodeError, *xcode.SpecialCodeError:
		return http.StatusInternalServerError, coded.Message(), true
	default:
		return http.StatusInternalServerError, coded.Message(), false
	}
}
