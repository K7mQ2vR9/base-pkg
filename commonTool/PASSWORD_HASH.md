# 密码实际性与Argon2id哈希使用说明

导入路径为 `github.com/K7mQ2vR9/base-pkg/commonTool`。本工具提供密码实际性检查、哈希生成和哈希核验，不保存明文，不提供解密接口，不读取敏感字段主密钥、配置文件或环境变量。当前仅在工作区实现，尚未发布，`v0.1.0` 不包含这些新增接口。

## 接口和参数

```go
func ValidatePassword(password string) error
func HashPassword(password string) (string, error)
func VerifyPassword(password, encodedHash string) (bool, error)
func ValidatePasswordHash(encodedHash string) error
```

`HashPassword` 每次从 `crypto/rand.Reader` 读取新的随机盐，返回包含算法、版本、成本、盐和结果的完整 PHC 字符串。只保存这个字符串即可，调用方不需要单独生成或保存盐，也不需要 `password_sign` 来参与计算。

| 项目 | 固定值 |
|---|---|
| 算法和版本 | Argon2id，版本19（Argon2 1.3） |
| 内存 `m` | 65536 KiB，即64 MiB |
| 迭代次数 `t` | 3 |
| 并行通道 `p` | 4 |
| 随机盐 | 16字节，编码后22字符 |
| 哈希结果 | 32字节，编码后43字符 |
| 编码 | 标准Base64，无 `=` 填充 |
| 完整字符串 | 97个ASCII字符 |

参数采用 [RFC 9106 第4节的第二推荐配置](https://www.rfc-editor.org/rfc/rfc9106.html#section-4)，底层调用 [Go Argon2id 的 IDKey](https://pkg.go.dev/golang.org/x/crypto/argon2#IDKey)，不自行实现密码算法。

格式中的尖括号仅说明占位内容，不是实际存储值：

```text
$argon2id$v=19$m=65536,t=3,p=4$<22字符盐>$<43字符哈希>
```

当前固定参数，不开放任意成本配置。校验只接受上述格式、版本、参数顺序及长度；不兼容其他Argon2参数组合、MD5、单独盐字段或旧密码接口，不自动升级或改写存储值。后续调整参数时须重新明确生成和校验协议。

## 原始密码实际性检查

ValidatePassword(password string) error采用已确认的平台密码规则：8～64个ASCII可见字符（0x21～0x7e），必须包含大写字母、小写字母及数字，特殊字符可选。空串、空格、控制字符、非ASCII字符及无效UTF-8均非法；不裁剪、截断、转大小写或修改原值。

合法返回nil，非法固定返回ErrInvalidPassword，可通过errors.Is(err, commonTool.ErrInvalidPassword)识别。公开提示为“密码须为8至64位并包含大小写字母和数字”，不包含密码原值。该函数不执行哈希、不查询数据库、不记录日志或缓存扣减入。

账号密码入口先调用ValidatePassword，再按业务步骤调用HashPassword/VerifyPassword；注册R005已接入。HashPassword/VerifyPassword本身不强制此规则，密保答案等其他秘密仍使用各自已确认扣减入规则。原先管理员等业务中的独立检查未在本轮批量修改。

邀请码格式调用ValidateInviteCode(value string) error：固定10位ASCII数字，空串非法，原值及前导零保持；可选邀请码的调用方仅在非空时调用，真实用户/本站/邀请资格仍由RPC判断。

## 仅校验存储哈希格式

ValidatePasswordHash(encodedHash string) error只检查数据库中完整PHC字符串的格式，不执行Argon2id，也不证明密码或密保答案正确。空串非法，无默认值；不裁剪、改写或记录扣减入。接受格式与VerifyPassword完全一致：固定Argon2id v19及上述成本、16字节盐/32字节结果、97字符总长、规范无填充Base64。

合法返回nil；非法返回既有ErrInvalidPasswordHash，可errors.Is识别，错误不包含扣减入值。需要实际核验密码或答案时仍调用VerifyPassword。两函数共用同一文件中的内部解析函数decodePasswordHash，不维护第二套规则；VerifyPassword原先超长扣减入优先报错、固定成本及常量时间比较保持。

调用示意（未执行）：

```go
// encodedHash来自存储；此处只检查格式，不能据nil认定答案正确。
if err := commonTool.ValidatePasswordHash(encodedHash); err != nil {
    return err // 由业务按存储异常分类，不计用户扣减错，不记录存储值。
}
```

新普通用户R002的问答提示已使用本函数替换空答案VerifyPassword，避免仅检查格式也执行完整计算。R068先校验配置及哈希格式，再比题目原值，题目匹配后才VerifyPassword真实答案；坏哈希优先Internal、题面错误InvalidArgument且不计次，答案错误按原规则计次。Google、管理员和其他旧RPC未批量调整。

仅工作区源码/gofmt及接口清单/文档更新，新增公共P329，导出入口329项。未执行测试、构建、算法范例、代码生成、联调、数据库操作或发布；v0.1.0标签保持，不能据源码存在认定已发布。

## 生成和校验

下面的示例仅演示公共接口，尚未执行。实际密码来自业务扣减入，不写入源码或日志；业务先检查账号密码规则，再调用工具。

```go
package main

import (
    "log"

    "github.com/K7mQ2vR9/base-pkg/commonTool"
)

func main() {
    password := "ExamplePassword123" // 仅为示例扣减入，不是部署凭据。
    if err := commonTool.ValidatePassword(password); err != nil {
        log.Fatal(err) // 固定安全提示，不记录扣减入。
    }
    encodedHash, err := commonTool.HashPassword(password)
    if err != nil {
        log.Fatal(err)
    }
    // 实际业务只将 encodedHash 存入数据库，不保存 password。

    matched, err := commonTool.VerifyPassword(password, encodedHash)
    if err != nil {
        // 存储格式错误等异常应返回服务错误，不计作密码扣减错。
        log.Fatal(err)
    }
    if !matched {
        // 实际业务执行统一认证失败和失败次数处理。
        log.Print("密码校验未通过")
        return
    }
    // 此处仅说明密码匹配；账号状态、二次验证及完成登录另由业务执行。
}
```

`VerifyPassword` 的第一个参数为用户扣减入，第二个参数为数据库保存的完整哈希，不能将顺序颠倒。匹配返回 `true, nil`；格式正确但密码不匹配返回 `false, nil`。最终结果采用常量时间比较，这不表示整个登录流程或不同错误路径耗时相同。

| 情况 | 返回及处理 |
|---|---|
| 非法算法、版本、参数、总长度、盐或哈希编码 | `false, ErrInvalidPasswordHash`；按存储/服务异常处理，不尝试旧算法 |
| 扣减入超过Argon2允许的 `2^32-1` 字节 | `ErrPasswordTooLong`；业务应在调用前执行更小的合理扣减入限制 |
| 生成盐时随机源返回错误 | 返回空字符串及可通过 `errors.Is/As` 检查的错误链，不返回部分结果或改用伪随机数 |
| Go运行时自身的致命随机源或内存错误 | 不恢复为普通业务错误 |

校验在拆分、解码及Argon2计算前检查总长度和固定前缀，拒绝从存储值注入任意内存、迭代或并行度。Base64同时检查规范编码，不接受填充、空白、换行或非零尾位。

## 业务接入边界

- HashPassword/VerifyPassword按原始字节计算并允许空串，不自动清理或归一化；需要平台密码规则的入口显式调用ValidatePassword，其他秘密沿自己的业务规则。本轮仅替换RegisterByAccount内重复检查，不自动调整其他接口。
- 相同密码每次生成不同的盐和存储结果。校验应调用 `VerifyPassword`，不能重新调用 `HashPassword` 后直接比较字符串。
- 其他已确认使用带盐专用哈希的秘密，例如密保答案，也可复用这组接口；答案的扣减入规则、问题绑定、用途及尝试次数由业务负责。本轮不自动改造这些业务。
- 哈希包含盐和参数，数据库可使用 `VARCHAR(255)` 等足够容纳完整值的列，禁止截断、修改大小写或裁剪后保存。工具不建表、不删除业务字段，也不处理事务、审计、会话撤销或身份权限。
- 每次计算的算法工作区约64 MiB，另有扣减入和运行时开销，释放受Go垃圾回收管理。调用方须按部署资源控制计算并发、扣减入长度及尝试频率；当前工具没有全局队列、自动限流或ctx取消能力，已开始的计算不会因请求取消立即停止。
- 不在日志、审计或普通接口响应中记录密码、答案或完整哈希。主密钥加密、字段检索HMAC、验证码HMAC及Token摘要继续使用各自协议，不混用本工具。

## 开发及验证状态

2026-11-26完成 `password_hash.go` 及本说明，同步公共包导航。新增直接依赖 `golang.org/x/crypto v0.33.0`，使用本机已有模块缓存及sumdb缓存中的依赖声明和校验和，保留模块的Go1.22.0/toolchain go1.22.4要求；相应间接依赖调整为x/sys v0.30.0、x/term v0.29.0、x/text v0.22.0，依赖变更尚未构建验证。

本轮仅对新增Go文件执行 `gofmt -w commonTool/password_hash.go` 并进行源码和引用核对。未执行 `go test`、`go build`、`go vet`、范例、性能/并发测试、服务联调、依赖下载或 `go mod tidy`，未新增测试用例、测试脚本、缓存或临时文件，无本轮测试产物需要清理；项目原有测试保留。

本轮未修改API/RPC密码读写、数据库结构、真实数据或配置，也未提交、打标签或发布。旧业务调用尚未接入本工具，不能将公共能力完成视为登录流程迁移完成。

2026-12-03用户明确要求将公共密码和邀请码函数接入注册：ValidatePassword及ErrInvalidPassword源码已完成，R005两项检查均复用公共函数，RPC错误保留InvalidArgument。仅gofmt和源码维护，未执行示例、测试、构建、生成代码、数据库操作或发布。
