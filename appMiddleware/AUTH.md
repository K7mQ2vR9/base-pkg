# HTTP认证与RPC准入白名单

白名单配置、接口和匹配方式保持不变：`map[string]int`，值不参与判断，支持精确路径和以 `/` 开头、尾部 `*` 的字符串前缀匹配。例如 `/public` 不匹配 `/public/child`，`/open*` 仍匹配 `/open/item` 和 `/opener`。运行中不要并发修改传入的白名单 map。

HTTP白名单只豁免“必须登录”，请求头、正文、解密、认证和已接入的服务状态检查均按各自规则执行。RPC采用独立的metadata准入规则，白名单只豁免business-code必填，用户身份由API层校验。

## HTTP 认证

| 请求/回调结果 | 白名单接口 | 非白名单接口 |
|---|---|---|
| 未提供 Token（含空值/纯空白） | uid=0，匿名放行 | 返回未登录 |
| Token 回调返回 uid=0、err=nil | uid=0，匿名放行 | 返回未登录 |
| Token 回调返回 uid>0、err=nil | 注入用户身份后放行 | 注入用户身份后放行 |
| Token 无效、过期或回调返回错误 | 返回认证错误 | 返回认证错误 |
| 回调返回 uid=-1 | 返回无权限 | 返回无权限 |
| 其他负数 UID | 返回 Token 无效 | 返回 Token 无效 |
| 非空扩展信息不是合法 JSON | 返回服务不可用 | 返回服务不可用 |

没有 Token 时不调用 Token 校验回调；启动装配仍要求提供认证回调。回调须核实已提供的 Token，只有真实匿名结果才能返回 `0,nil`；**无效或过期 Token 必须返回 error**。中间件不能凭返回的 0 区分业务主动允许匿名与业务错误地忽略了校验失败。

`CheckRequestTokenFuncWithUserInfo` 支持用户扩展 JSON。匿名放行时显式写入 metadata 的 `token-uid="0"` 并清空 `headInfo.GetUserInfo(ctx)`，不会继承父上下文已有的用户 ID/扩展信息。正数 UID 只使用回调给出的身份及 JSON；原请求上下文不修改。非法 JSON 即使配合 uid=0 也拒绝，合法 JSON 在匿名时丢弃。

认证后通过新 ctx 记录的业务日志同步用户 ID，匿名记为 `"0"`，用户扩展 JSON 不进入日志。业务调用 SetBusinessCode 时同步当前分支的日志标识；接入与上下文边界见 [日志同步说明](../headInfo/LOG_CONTEXT.md)。

三种现有回调接口保留。仅返回整数的 `CheckRequestTokenFunc`：0 表示正常匿名、-1 无权限、其他负数无效；原来把过期/无效 Token 返回 0 的业务实现需要改为负数，或改用可返回 error 的接口。不要让真实认证失败表现为正常匿名。

错误响应沿用既有协议 HTTP200 与业务 code：未登录401、Token无效402、无权限405；特殊错误按原安全映射处理，不回显底层诊断。请求头400、正文413等入口错误仍保留各自 HTTP 状态。此处没有重定义业务码或全局错误映射。

## API 装配示例

```go
package service

import (
    "github.com/K7mQ2vR9/base-pkg/app"
    "github.com/K7mQ2vR9/base-pkg/appMiddleware"
    "github.com/zeromicro/go-zero/rest"
)

// ConfigureAPI 在启动前装配；verify 验证 Token，serviceAvailable 检查服务状态。
// 两个回调均由业务提供，不能把无效 Token 返回为 0,nil,nil。
func ConfigureAPI(server *rest.Server,
    verify appMiddleware.CheckRequestTokenFuncWithUserInfo,
    serviceAvailable appMiddleware.CheckServiceStatusFunc) error {
    white := map[string]int{
        "/public": 1,
        "/open/*": 1,
    }
    // 先校验并创建独立状态组件，成功后再装配API链路，失败不追加中间件。
    serviceStatus, err := appMiddleware.NewCheckServiceStatusMiddleware(white,
        appMiddleware.WithCheckServiceStatusCheckOption(serviceAvailable),
    )
    if err != nil {
        return err
    }
    if err := app.NewServerMiddleware(server,
        app.WithWhiteHeaderPathSMOption(white),
        app.WithCheckTokenHandleWithUserInfoSMOption(verify),
    ).ApiUseMiddleware(); err != nil {
        return err
    }
    // 状态检查接在认证之后；匿名请求的 UID 为 0，Token 可能为空。
    server.Use(serviceStatus.Handle)
    return nil
}
```

启动代码必须检查 `ConfigureAPI` / `ApiUseMiddleware` 返回的错误，失败时记录原因、清理已创建的资源并停止启动。`ApiUseMiddleware` 在全部配置校验和组件创建成功后才追加中间件，缺少认证回调等配置错误不再直接panic，不会留下本次部分装配。

同一个 `ServerMiddleware` 实例成功后再次装配会返回错误，避免认证、解密等组件重复执行；初始化失败不标记成功。该保护不跨实例，同一Server不要反复创建装配对象；对象使用后不得复制，也不要在运行期间修改选项。

独立使用 `NewUserAgentMiddleware`、`NewUserAuthMiddlewareWithErr` 或 `NewCheckServiceStatusMiddleware` 时，构造函数均返回 `(组件指针, error)`；缺少回调或传入nil选项返回nil组件和错误，不保留旧单返回值入口。先检查错误，再通过 `server.Use(component.Handle)` 接入；回调签名、运行时错误响应和白名单规则保持。

服务状态组件应先构造成功，再装配API链路，并在认证之后追加其 `Handle`。构造函数统一校验缺失回调及nil选项，业务无需重复预检查回调；初始化失败由启动代码记录错误、清理已有资源并停止启动。所有请求（含白名单及匿名请求）仍执行服务状态检查，返回false时沿用原服务不可用响应，不新增白名单豁免或状态码。

server 使用 `app.NewServerWithCORS` 创建，保留 Trace 和单值业务头校验。服务状态中间件仍需显式接入，`ApiUseMiddleware` 不会自动配置业务状态回调。`CheckServiceStatusRequest` 与构造函数继续接收原白名单参数，但不会据此跳过状态检查，缺少回调或返回 false 均拒绝。

`ApiHeaderMiddleware` 对 GET、白名单及其他请求统一调用 `Head.Verify`。原 `CloseVerifyOption`、`NotVerify` 字段及 `SetNoVerify` 调用入口保留，但不再绕过校验。当前 `Head.Verify` 没有额外业务必填规则，本次没有擅自要求 business/source 等字段必填；实际单值格式检查仍由前置 `RequestHeaderMiddleware` 执行。

有效 CORS 预检仍由 CORS 中间件返回204，不当作需要登录的业务调用；入口 Trace/请求头校验照常执行。自定义 net/http 装配需要显式接入这些入口组件，单独使用认证组件不会自动补齐正文、请求头或状态检查。

## RPC metadata准入与项目白名单

API负责用户Token及登录身份校验；RPC入口不按UID是否缺失、是否为0或是否为正数决定放行，也不校验JWT或服务凭证。角色、菜单等业务权限判断仍保留在对应业务Logic中。

RPC处理顺序为：

```text
非空metadata → 合法W3C链路 → 已知字段格式 → 取消检查
→ 项目GetWhitePath → 非白名单要求business-code → 业务方法
```

| 情况 | 白名单 | 非白名单 |
|---|---|---|
| metadata缺失或为空 | InvalidArgument | InvalidArgument |
| traceparent缺失、非法或与活动链路冲突 | InvalidArgument | InvalidArgument |
| 已知字段重复或UID/IP格式非法 | InvalidArgument | InvalidArgument |
| 协议校验成功，business-code缺失或空字符串 | 放行 | Unauthenticated |
| 协议校验成功，business-code非空 | 放行 | 放行 |
| UID缺失、空、0或合法正数 | 不参与登录判断 | 不参与登录判断 |

UID/IP格式检查属于传输协议检查，不代表验证用户身份。metadata及business-code的存在也不构成密码学调用方身份验证。API继续执行自己的Token、用户及HTTP白名单规则，不因本次RPC调整放宽。

名单只由项目的GetWhitePath显式配置，不从ServiceDesc自动生成，不自动将所有方法加入名单。nil回调或空map表示所有方法都要求business-code；map值不参与判断。完整方法名包括proto服务名和方法名，大小写以生成代码中的FullMethod为准。

```go
package middleware

import (
    "context"

    "github.com/K7mQ2vR9/base-pkg/appMiddleware"
    "google.golang.org/grpc"
)

// GetWhitePath 只配置允许缺少business-code的RPC方法，仍要求metadata和合法Trace。
func GetWhitePath(ctx context.Context) map[string]int {
    return map[string]int{
        "/catalog.CatalogService/ListPublic": 1,
    }
}

// RPCAuthOption 接入本项目显式名单，RPC入口不判断用户登录。
func RPCAuthOption() grpc.ServerOption {
    return appMiddleware.NewRpcAuthMiddleware().ServerOption(GetWhitePath)
}
```

原生gRPC使用grpc.NewServer(option)，go-zero使用server.AddOptions(option)，同一Server只设置一次主UnaryInterceptor，使Trace校验先于原生Span。其他拦截器可继续按普通链追加。

当前NewRpcAuthMiddleware无参数、只返回组件指针；已删除CheckRPCRequestFunc、认证回调和UID登录分支，不保留旧构造签名包装。该接口调整尚未发布到v0.1.0，本地工作区可使用；独立消费者须等待新版本发布并同步依赖后接入。

API扩展用户JSON不自动进入RPC；用户ID只作为业务上下文传递，语言、Trace和其他metadata继续沿用原协议，错误仍使用标准gRPC状态及平台详情映射。
