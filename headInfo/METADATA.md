# 请求业务 metadata

来源业务business统一由Head校验：实际UTF-8，最多50个Unicode字符，缺失/单个空值允许，无枚举，不新增必填。HTTP NormalizeHTTPHeaders与Head.Verify、RPC ValidateMetadata复用同一内部规则；白名单/GET不豁免，重复值仍拒绝，错误不回显原文。HTTP沿400/code400，RPC沿InvalidArgument；业务通过GetBusiness读取，不再重复验证。business不是8位站点编码business-code，也不授予身份/权限；现有Head取值行为保持，校验不截断或改写。

API 完成请求头装配和认证后，将业务字段写入出站 metadata；RPC 通过 `RpcAuthMiddleware.ServerOption` 校验，再复制为当前请求的入站/出站 metadata。业务继续使用现有 `headInfo.Get...` 函数，参数和返回类型不变。

自定义字段已与 HTTP 一起统一为中划线，不读取下划线旧名。具体更名列表及客户端调整见 [HTTP 传扣减字段命名](HTTP_HEADERS.md)。原终端 `User-Agent` 通过 `client-user-agent` 传递，与 gRPC 保留的 `user-agent` 分开；业务 JSON 标签不变。

## 单值规则

以下字段每个最多一个值，**内容相同的重复值也拒绝**，不拼接、不任取首个或末个：

| 分类 | 字段 |
|---|---|
| 认证与身份 | authorization-jwt、token-uid、token-uid-role |
| 地址 | client-ip、admin-client-ip |
| 请求与来源 | req-path、version、source、client-user-agent、origin-url、device-id |
| 业务与显示 | business、business-code、content-language、timezone |
| RPC 诊断 | rpc-name |

可选字段缺失或只有一个空字符串时允许，以兼容 API 初始化时写入的空字段。存在字段但值列表为 nil/空列表，或包含两个以上值，均属于非法结构。

未知自定义字段保留多值能力，不修改或丢弃其值。`tracestate` 不属于业务单值字段，继续遵循原有 W3C 规则；`traceparent` 的必填、格式与重复规则仍由 [统一请求 ID 规则](TRACE_ID.md) 管理。

## UID 与 IP 格式

非空`source`仅允许`PC`、`H5`、`IOS`、`Android`，由ValidateMetadata复用headInfo.IsValidSource严格校验，大小写不同、带空白或APP均返回InvalidArgument，不裁剪、转换或补默认值。空值/缺失保留原必填规则；业务只读取原值，不重复校验头枚举。APP仅为GetTerminal的汇总分类，不是请求枚举。

非空business-code必须为固定8位ASCII数字0-9，复用headInfo.IsValidBusinessCode，不裁剪或转整数，前导零保留；纯空白、符号、字母和Unicode数字均拒绝。该规则由公共RPC中间件在调用业务前执行，白名单只豁免必填而不豁免格式。缺失/单个空字符串仍交由现有必填规则判断，非白名单返回Unauthenticated；非法非空编码返回InvalidArgument。业务只做站点授权，不重复格式判断。

非空device-id须为实际UTF-8且最多64个Unicode字符，由ValidateMetadata复用headInfo.IsValidDeviceID，非法返回InvalidArgument。空值/缺失仍可选，不改变内容或截断；业务不重复检查当前终端头，查询/删除参数中的目标设备ID在扣减入边界复用公共函数。

非空 `token-uid` 只接受 ASCII 十进制数字，范围 **0..9223372036854775807**，允许前导零。拒绝正负号、首尾空白、小数、科学计数法、十六进制及溢出；空值或 0 表示未设置身份。角色文本不在本层解析，单个字符串中的角色表示保持不变。

`client-ip` 和 `admin-client-ip` 非空值必须为纯 IPv4/IPv6 地址，拒绝端口、IPv6 zone、CIDR、地址列表、域名和首尾空白。Getter 返回规范化地址，IPv4-mapped IPv6（如 `::ffff:192.0.2.1`）扣减出 `192.0.2.1`；校验器本身不改写原 metadata。

除source、business-code、device-id、UID及IP外，其他字段只检查单值结构，不新增版本、语言、时区或业务文本约束，也不修剪文本。

## RPC 入口与错误

```text
非空 metadata → 实际 W3C Trace → ValidateMetadata → 上下文/日志装配
→ 取消检查 → 调用方认证 → 匿名白名单判断 → 业务
```

`headInfo.ValidateMetadata(md)` 只检查上述业务字段，不要求 metadata 或 Trace 必须存在，不能单独替代完整 RPC 入口。错误支持 `errors.Is(err, headInfo.ErrInvalidMetadata)`，文本只包含字段名与规则，不回显令牌、UID 或 IP 原文。

RPC 将非法业务 metadata 转换为 **gRPC InvalidArgument**，公开方法也不豁免。失败不执行白名单回调、认证回调或业务；公共 RPC 客户端按既有转换还原为业务 code400。

结构校验不证明调用方身份，也不证明 UID、角色或 IP 真实可信；原有认证回调、调用方信任与 HTTP 可信代理规则继续负责这些判断。

用户身份由API层校验。RPC入口不根据UID缺失、空或0判断是否允许调用；所有方法仍要求非空metadata、合法Trace和字段格式，项目GetWhitePath白名单只豁免business-code必填，非白名单缺少该字段返回Unauthenticated。UID作为业务上下文传递，不构成RPC登录准入条件。完整约定见 [HTTP认证与RPC准入](../appMiddleware/AUTH.md)。

## Getter 与 Setter

- Getter 保持读取**出站** metadata，不自动回退入站字段；RPC 标准入口已完成复制。
- 缺失、空值、重复或非法 UID 返回 0；两种 IP 的非法或重复值返回空字符串；其他字符串字段重复时返回空字符串。nil ctx 按未设置处理。
- `GetTerminal` 继续将唯一 IOS/Android 映射为 APP；`GetOriginHostUrl` 保持既有协议文本移除规则，不在本轮改为 URL 解析。
- `SetTokenUid` 复制出站 metadata，`SetBusinessCode` 分别复制入站与出站 metadata 后覆盖单个值；不改原上下文、其他字段或 Trace，保留父级取消、截止时间和值。
- 两个 Setter 同步覆盖 LogKeys 中相应日志字段，HTTP 保持字符串、RPC 保持字符串列表；使用返回的新 ctx 记录后续日志，见 [日志同步说明](LOG_CONTEXT.md)。
- Setter 不校验格式或身份；写入非法 UID 后，Getter 返回 0，RPC 入口返回明确错误。

创建 metadata 使用 `metadata.Pairs` / `md.Set` 等标准 API，保持键名规范化。`ValidateMetadata` 对直接传入的原始 map 会合并大小写别名检查；不要手工构造混用大小写的重复键后再存入 gRPC 上下文，因为 gRPC 的上下文读取 API 已经会规范化键名，可能覆盖别名信息。

HTTP 入口的已知单值业务头现在按 [HTTP 请求头规则](HTTP_HEADERS.md) 校验，与 RPC 字段集合分别管理。登录用户扩展 JSON 仍不自动复制为 RPC metadata。

## 请求头装配与已有字段合并

`HeadInMetadata(ctx, head)` 在已有**出站** metadata 副本上覆盖 Head 的15个平台字段，保留其他自定义字段及其多值顺序，包含通过 `metadata.AppendToOutgoingContext` 追加的内容。它不从入站 metadata 自动补字段，不修改父上下文或其他分支。

平台字段覆盖、旧W3C字段清理和当前链路注入在同一个独立副本上完成，再创建出站上下文；链路注入不再重复提取、复制出站metadata。`SetTrace` / `EnsureTrace` 单独调用时仍先取得独立副本，保持父上下文及并行分支隔离。

平台字段包括令牌、用户ID/角色、双IP、请求路径、版本/来源、业务/业务标识、语言、Origin、时区、终端UA和设备标识。同名平台字段无论旧值有多少个，均被当前 Head 覆盖为单值；当前值为空时也覆盖为空。因此 HTTP 入口不会因保留自定义字段而沿用父上下文的旧用户身份、角色或令牌。后续身份仍由认证回调确认，不信任客户端自填UID/角色头。

原出站 `traceparent`/`tracestate` 先清除，仅从当前活动 Trace 上下文按既有规则重新注入，不采用 `Head.Trace` 或旧出站字段作为链路来源；没有活动 Trace 时不会在此生成ID，须按标准入口先初始化链路。`rpc-name` 不属于 Head 的字段，保留至客户端拦截器按当前目标覆盖。

不要把只应在API进程内使用的敏感数据写入出站metadata；自定义字段现在会继续传入RPC。用户扩展JSON仍只通过请求ctx保留，不自动成为metadata。自定义字段不会因此加入日志名单，也不新增未知字段校验、旧名称映射或业务身份认证规则。

```go
package main

import (
    "context"
    "fmt"

    "github.com/K7mQ2vR9/base-pkg/consts"
    "github.com/K7mQ2vR9/base-pkg/headInfo"
    "google.golang.org/grpc/metadata"
)

func main() {
    ctx, err := headInfo.SetTrace(context.Background(), "1234567890abcdef1234567890abcdef")
    if err != nil {
        panic(err)
    }
    ctx = metadata.AppendToOutgoingContext(ctx,
        "custom-tags", "one", "custom-tags", "two",
        consts.TokenUid, "999",
    )
    // 请求头装配前的身份不能继承到新请求，当前空UID覆盖旧值。
    next := headInfo.HeadInMetadata(ctx, headInfo.Head{
        ReqPath: "/items",
        BusinessCode: "10000001",
        ContentLanguage: "zh-CN",
    })
    md, _ := metadata.FromOutgoingContext(next)
    fmt.Println(md.Get("custom-tags"), headInfo.GetTokenUid(next), headInfo.GetBusinessCode(next))
    fmt.Println(headInfo.GetTokenUid(ctx), headInfo.GetTrace(next))
}
```

扣减出为 `[one two] 0 catalog` 和 `999 1234567890abcdef1234567890abcdef`：自定义多值保留，新请求的旧身份被清除，原分支和统一Trace保持。

## 本地读写示例

以下 main 可直接运行，不连接外部服务，只演示结构和 Getter，不是认证实现。

```go
package main

import (
    "context"
    "errors"
    "fmt"

    "github.com/K7mQ2vR9/base-pkg/consts"
    "github.com/K7mQ2vR9/base-pkg/headInfo"
    "google.golang.org/grpc/metadata"
)

func main() {
    ctx, err := headInfo.SetTrace(context.Background(), "1234567890abcdef1234567890abcdef")
    if err != nil {
        panic(err)
    }
    ctx = headInfo.SetTokenUid(ctx, "0012")
    md, _ := metadata.FromOutgoingContext(ctx)
    md.Set(consts.ClientIp, "::ffff:192.0.2.1")
    md.Set("custom-values", "a", "b")
    if err := headInfo.ValidateMetadata(md); err != nil {
        panic(err)
    }
    ctx = metadata.NewOutgoingContext(ctx, md)
    fmt.Println(headInfo.GetTokenUid(ctx), headInfo.GetClientIp(ctx))

    invalid := md.Copy()
    invalid.Set(consts.TokenUid, "1", "2")
    invalidCtx := metadata.NewOutgoingContext(ctx, invalid)
    fmt.Println(headInfo.GetTokenUid(invalidCtx),
        errors.Is(headInfo.ValidateMetadata(invalid), headInfo.ErrInvalidMetadata))
    fmt.Println(headInfo.GetTokenUid(ctx))
}
```

扣减出依次为 `12 192.0.2.1`、`0 true`、`12`：重复 UID 不会拼接成 12，原分支也未受影响。

## RPC 装配示例

下面返回包含完整入口校验的选项，认证回调和公开方法列表由业务提供。原生 gRPC 创建服务器时使用，go-zero 则调用 `server.AddOptions(option)`，与现有接入方式一致。

```go
package service

import (
    "github.com/K7mQ2vR9/base-pkg/appMiddleware"
    "google.golang.org/grpc"
)

// MetadataAuthOption 在认证与业务之前校验 Trace 及已知业务 metadata。
func MetadataAuthOption(check appMiddleware.CheckRPCRequestFunc,
    publicMethods appMiddleware.PathWhiteHandle) (grpc.ServerOption, error) {
    auth, err := appMiddleware.NewRpcAuthMiddleware(check)
    if err != nil {
        return nil, err
    }
    return auth.ServerOption(publicMethods), nil
}
```

同一 Server 只设置一次主 UnaryInterceptor。正常下游调用继续沿用当前 ctx，客户端拦截器复制 metadata 并更新独立 rpc-name，不为同一链路重新生成 Trace ID。
