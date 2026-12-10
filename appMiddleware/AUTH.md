# HTTP认证与RPC准入白名单

白名单配置、接口和匹配方式保持不变：`map[string]int`，值不参与判断，支持精确路径和以 `/` 开头、尾部 `*` 的字符串前缀匹配。例如 `/public` 不匹配 `/public/child`，`/open*` 仍匹配 `/open/item` 和 `/opener`。运行中不要并发修改传入的白名单 map。

HTTP白名单只豁免“必须登录”，请求头、正文、解密、认证和已接入的服务状态检查均按各自规则执行。RPC采用独立的metadata准入规则，白名单只豁免business-code必填，用户身份由API层校验。

Head层统一校验非空business-code为8位ASCII数字，保留前导零且不裁剪；HTTP非法头返回HTTP400/code400，RPC返回InvalidArgument，白名单同样不能携带非法非空编码。原登录未选站的缺省规则保留。业务继续做站点存在性与授权，归属和授权数组的数据边界复用同一公共格式函数，不在业务里重写请求头校验。

非空device-id也由Head统一校验为最多64个实际Unicode字符，错误映射及白名单规则相同，缺失/空值维持可选。业务不重复判断当前终端头长度，目标设备请求体在参数边界复用headInfo.IsValidDeviceID，查询仍可省略、删除仍必填，其他权限规则保持。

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

错误响应统一HTTP200：显式未登录401、登录失效402，其余逻辑失败500，data={}。回调须用xcode.TokenInvalid或TokenInvalidWithMsg明确标记无效/过期/撤销Token，未登录使用UserNotFound或TokenNotLoginWithMsg；普通RPC Unauthenticated/同码业务错误不自动当作登录态。未知回调异常、权限拒绝、服务故障及取消/超时均不伪装402；TokenSpecial保留标记与错误链，不再把任意错误默认归为TokenInvalid。原负数UID语义保留，无权限最终外层code500，不再扣减出405。请求头400、正文413等早期HTTP状态保留。

## 用户信息Map读取

管理员API使用`headInfo.GetAdminUserInfoMap(ctx)`，普通前端用户API使用`headInfo.GetUserInfoMap(ctx)`，均返回`(map[string]any, error)`；原`GetUserInfo(ctx)`仍返回原始JSON副本。

这两个入口读取同一个当前请求扩展槽位，共用解析逻辑，不存储两套身份，也不根据名称鉴权。管理员/普通用户分别由各自服务的认证回调核实Token并注入相应JSON，不能把换用Getter当成身份切换。公共包不要求特定字段或管理员枚举，也不代查RPC/数据库；前端API只返回UID、尚未注入JSON时，Getter返回缺失错误，不自行补齐资料。

```go
// 管理员API的已认证业务处理，不能直接把整份info写日志或转发前端。
info, err := headInfo.GetAdminUserInfoMap(ctx)
if err != nil {
    return err // 按所在API的错误协议处理，不继续执行需要用户信息的业务。
}
name, _ := info["name"].(string) // 必填场景须自行处理缺失/类型错误。
_ = name
```

```go
// 普通前端用户API在自己的认证链路之后读取，不在管理员流程中用它切换身份。
user, err := headInfo.GetUserInfoMap(ctx)
if err != nil {
    return err
}
_ = user
```

返回值每次独立解析，包括嵌套map/数组；修改返回内容不改变上下文或其他读取结果。JSON字符串、布尔、null字段、数组及对象保持对应类型，所有数字使用`json.Number`，需要整数时用其`Int64()`并处理转换错误，不断言为`int`或默认转成`float64`。管理员当前JSON的userId、businessCode原本为字符串，保持字符串和前导零。

`errors.Is(err, headInfo.ErrUserInfoMissing)`识别nil上下文/信息缺失；`errors.Is(err, headInfo.ErrInvalidUserInfo)`识别非UTF-8、损坏或非对象JSON、null顶层及尾随内容。失败返回nil map，不扣减出用户JSON或部分解析结果；`{}`是合法对象，具体字段校验由调用服务负责。错误如何映射由API按认证阶段及场景决定，不能将缺失/格式错误直接作为匿名放行。函数不检查登录状态/UID或权限，不自动跨RPC透传。以上示例未运行，新增函数仅当前工作区源码具备，未发布或测试/构建。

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

非空source在HTTP前置校验、Head.Verify及RPC ValidateMetadata中统一精确匹配PC/H5/IOS/Android，大小写或空白错误不自动修正，APP不作为请求枚举。非法值在业务前报HTTP400/RPC InvalidArgument，白名单不豁免；缺失/空值和CORS预检保留原规则，不新增全局必填条件。

实际 CORS 预检仍由 CORS 中间件返回204，不当作需要登录的业务调用；入口 Trace/请求头校验照常执行。自定义 net/http 装配需要显式接入这些入口组件，单独使用认证组件不会自动补齐正文、请求头或状态检查。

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

UID/IP格式检查属于传扣减协议检查，不代表验证用户身份。metadata及business-code的存在也不构成密码学调用方身份验证。API继续执行自己的Token、用户及HTTP白名单规则，不因本次RPC调整放宽。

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
