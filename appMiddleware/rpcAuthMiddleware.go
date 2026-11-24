package appMiddleware

import (
	"context"
	"runtime/debug"

	"github.com/K7mQ2vR9/base-pkg/headInfo"
	"github.com/K7mQ2vR9/base-pkg/result/xcode"
	"github.com/zeromicro/go-zero/core/logc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// RpcAuthMiddleware 仅执行RPC metadata准入和链路协议检查，不校验用户登录、JWT或服务身份。
// 所有方法要求非空metadata和合法Trace；白名单只豁免business-code必填，API另行校验用户身份。
type RpcAuthMiddleware struct{}

// PathWhiteHandle 返回豁免business-code必填的方法列表，nil或空名单表示不豁免任何方法。
// map值不参与判断，支持完整方法名及以*结尾的路径前缀；不豁免metadata、Trace及字段格式校验。
type PathWhiteHandle func(ctx context.Context) map[string]int

// NewRpcAuthMiddleware 创建无状态的RPC准入组件，不接收用户认证回调，也不按UID决定放行。
// business-code必填豁免在ServerOption中通过各项目自己的GetWhitePath显式配置。
func NewRpcAuthMiddleware() *RpcAuthMiddleware {
	return &RpcAuthMiddleware{}
}

// ServerOption 在原生 gRPC 链路拦截器前校验 W3C 上下文与业务 metadata 的单值/UID/IP 规则。
// 缺失或非法链路、已知业务字段重复或格式非法均直接拒绝，包括公开方法。
// 入站 Trace 与已有活动链路不一致同样返回 InvalidArgument；相同则保留当前 Span，不生成新 ID。
// 协议检查成功后，非白名单缺少business-code返回Unauthenticated；UID缺失、空或0不构成登录拒绝。
// go-zero 使用 server.AddOptions(auth.ServerOption(white))；同一 Server 仅设置一次主 UnaryInterceptor。
func (m *RpcAuthMiddleware) ServerOption(getPathWhite PathWhiteHandle) grpc.ServerOption {
	return grpc.UnaryInterceptor(m.handle(getPathWhite))
}

// handle 先统一校验metadata和W3C，再用白名单决定是否要求非空business-code。
// UID仍可作为上下文传递并接受格式校验，但不参与用户身份鉴权；业务错误映射保持原规则。
func (m *RpcAuthMiddleware) handle(getPathWhite PathWhiteHandle) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if p := recover(); p != nil {
				logc.Errorf(ctx, "RPC panic: %v\n%s", p, debug.Stack())
				resp = nil
				err = status.Error(codes.Internal, "Internal Server Error")
			}
		}()

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok || len(md) == 0 {
			return nil, status.Error(codes.InvalidArgument, "RPC metadata is required")
		}
		md = md.Copy()
		ctx, err = headInfo.ExtractTrace(ctx, md)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if err := headInfo.ValidateMetadata(md); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		ctx = metadata.NewIncomingContext(ctx, md.Copy())
		ctx = metadata.NewOutgoingContext(ctx, md.Copy())
		ctx = headInfo.ContextMetadataInLog(ctx, md)
		if err := ctx.Err(); err != nil {
			return nil, xcode.ToGRPCStatus(err).Err()
		}

		var white map[string]int
		if getPathWhite != nil {
			white = getPathWhite(ctx)
		}
		// 只按项目显式名单豁免业务标识，不将用户ID或JWT当作此层的准入条件。
		if !isWhitelistedPath(info.FullMethod, white) && headInfo.GetBusinessCode(ctx) == "" {
			return nil, status.Error(codes.Unauthenticated, "business-code is required")
		}

		resp, err = handler(ctx, req)
		if err != nil {
			st := xcode.ToGRPCStatus(err)
			if st.Code() == codes.Internal || st.Code() == codes.Unknown || st.Code() == codes.DataLoss {
				logc.Errorf(ctx, "RPC request failed: %v", err)
			}
			return nil, st.Err()
		}
		return resp, nil
	}
}
