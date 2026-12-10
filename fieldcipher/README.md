# 敏感字段加密与检索

`github.com/K7mQ2vR9/base-pkg/fieldcipher`提供独立实例的AES-256-GCM字段加解密及HMAC-SHA256精确检索。从一个主密钥通过HKDF-SHA256派生两个用途的密钥，构造时优先读取约定环境变量；不绑定ORM、HTTP或RPC，不自动处理JSON、配置文件、数据库或权限。

适用字段由业务平台明确，组件不自动识别敏感字段。当前平台约定登录账号、联系方式等需要还原的内容加密保存，精确查找另存索引；IP、设备信息及请求域名等已确认的明文字段不因此增加加密要求。密码和密保答案的专用哈希、验证码和密码失败计数的HMAC属于其他用途，不直接套用字段检索协议。

本组件为当前工作区新增能力，尚未包含在已发布的v0.1.0中，未发布新版本。

## 接口与初始化

```go
type Config struct {
    KeyId     string
    KeyBase64 string
}

const KeyEnv = "SENSITIVE_FIELDS_KEY_BASE64"

func New(config Config) (*Cipher, error)
func (c *Cipher) Encrypt(purpose, plaintext string) (string, error)
func (c *Cipher) Decrypt(purpose, ciphertext string) (string, error)
func (c *Cipher) Index(purpose, value string) (string, error)
```

`KeyId`为1～32位ASCII英文字母、数字、下划线或中划线，区分大小写，无默认值，不裁剪空白或自动生成。它是公开的密钥版本标识，不是密钥；每个标识固定对应一份密钥材料，保存在密文及其认证数据中。

`KeyBase64`为32字节随机主密钥的无填充标准Base64，规范长度43字符。禁止空值、填充、空白、换行和非规范编码，不裁剪或改写扣减入。服务启动层加载自己的配置文件，将字段配置传给New；New不解析文件，也不自动展开配置值中的`${...}`表达式。

主密钥和标识分别选择来源，环境变量优先级固定：

| 配置字段 | 优先读取的环境变量 |
|---|---|
| KeyId | SENSITIVE_FIELDS_KEY_ID |
| KeyBase64 | SENSITIVE_FIELDS_KEY_BASE64 |

| 对应环境变量状态 | 配置字段 | New的行为 |
|---|---|---|
| 未设置 | 合法 | 使用配置字段 |
| 存在且合法 | 任意，包括空或非法 | 使用环境变量 |
| 存在但为空或非法 | 任意，包括合法值 | ErrInvalidConfig，不回退配置 |
| 未设置 | 空或非法 | ErrInvalidConfig |

两项独立按对应来源规则读取，最终必须提供一组实际且真实对应的标识及主密钥。环境变量是否存在通过os.LookupEnv判断，每次New各读取一次。业务在启动时调用New，失败必须停止启动；公共构造器只返回错误，不自行退出进程。成功实例只读、可并发共享，不因配置或环境改变而热更新，变更须重启生效。没有默认密钥/标识、隐式关闭、全局实例、请求ctx加密器或明文回退。

业务服务的配置结构可使用`SensitiveFields fieldcipher.Config`，对应的YAML如下。留空仅说明结构；如果环境变量也未设置，该示例会初始化失败，部署须通过对应配置文件字段或环境变量提供标识及真实随机密钥；key001只作标识示例，不是自动默认值：

```yaml
SensitiveFields:
  KeyId: "key001"
  KeyBase64: ""
```

删除原双字段配置，不保留旧字段、别名、双读或旧密钥尝试。当前项目没有旧数据，不增加历史转换、双密钥查询或轮换分支。

部署应提供加密安全随机源生成的专用主密钥，不能使用人类密码或自行拼凑的字符串代替。组件只检查长度及规范编码，不判断密钥熵，也不读取或比较JWT、配置解密、响应加密等其他服务配置；与这些用途的隔离由服务装配保证。不把Config整包写入日志，不随业务数据保存主密钥或派生密钥。

## 主密钥派生协议

采用[RFC 5869 HKDF](https://www.rfc-editor.org/rfc/rfc5869.html)的提取与扩展流程，使用已有`golang.org/x/crypto/hkdf`依赖，不自行实现KDF。协议扣减入固定为：

```text
hash = SHA-256
IKM  = Base64解码后的32字节主密钥
salt = UTF-8("field:derive:v1:")

EncryptKey = HKDF(hash, IKM, salt, UTF-8("field:aes-256-gcm:v1:"), 32字节)
IndexKey   = HKDF(hash, IKM, salt, UTF-8("field:hmac-sha256:v1:"), 32字节)
```

两个派生调用均执行Extract和Expand，各自读取32字节。这里的salt和info是固定公开协议标签，不是另一份部署密钥，也不是每次加密使用的随机nonce；禁止在业务中调整这些标签或直接把主密钥用作AES/HMAC密钥。更换主密钥或派生协议会改变加密与索引结果，当前不兼容旧双密钥协议。

Cipher实例只保存派生后的AES状态、索引密钥及已校验的非秘密KeyId，不保存主密钥配置，也不提供导出或运行时修改密钥的接口。字段的purpose仍通过下文协议参与认证和索引，不能因主密钥统一就省略业务用途。

## 用途及原始值

purpose由业务固定约定，例如`admin.account`、`user.login.email`，范围为1～256个UTF-8字节，不能含空白或控制字符。用途原始字节参与认证或HMAC，不自动调整大小写、去空白或规范化Unicode；变更用途会改变索引，并使原密文无法按新用途解密。

字段值按原始字节处理，不解析JSON，不去空白或归一化；空值也会产生密文和索引。账号是否合法、是否允许空联系方式、手机号格式及普通用户唯一范围由模型先判断，不以组件支持空值替代业务校验。若业务只接受UTF-8，应在调用前校验。

用途只绑定调用方明确提供的边界，不自动绑定租户、记录ID或访问权限。业务需要绑定租户等范围时须制定稳定、无歧义的用途协议，并在查询条件和授权中核对实际范围；不要从未校验的客户端参数随意拼接用途。

## 加密协议

密文格式固定为首版v1：

```text
field:v1:<KeyId>:RawStdBase64(nonce | ciphertext | tag)
nonce：12字节，每次从crypto/rand生成
tag：16字节GCM认证标签
```

示例结构为`field:v1:key001:<加密数据>`，其中v1是协议版本，key001是密钥标识。加密时使用当前实例的KeyId，业务不逐次传标识。

GCM附加认证数据按字节依次拼接：

```text
UTF-8("field:v1:")
| uint64BE(KeyId字节长度) | KeyId原始字节
| uint64BE(purpose字节长度) | purpose原始字节
```

长度均为8字节大端无符号整数；KeyId限定ASCII，purpose长度按UTF-8字节计算。前缀、标识和用途共同参与认证，修改标识或用途不能复用原密文。AES-GCM算法、HKDF派生及nonce规则保持原协议约定。

Decrypt先精确解析协议前缀和标识，必须与当前实例KeyId一致，再规范解码并认证。无填充标准Base64须通过严格解码及重编码比较；空载荷、额外分隔符、截断、非规范编码、未知标识、错误密钥、合法但不匹配的用途或认证失败统一ErrInvalidCiphertext，不返回部分明文。用途扣减入自身非法仍返回ErrInvalidPurpose。

用户已确认尚未上线，直接完善首版v1，不引入v2。缺少KeyId的草稿、配置密文v1:、响应加密格式及明文均不支持，不保留双格式兼容或转换工具；不通过替换字符串前缀模拟重新加密。

随机nonce意味着相同值每次得到不同密文，不能通过重新加密后比较或对密文建唯一索引实现查找。部署需按密钥生命周期管理同密钥加密量；本组件不自动轮换密钥或回写历史数据。

## HMAC检索协议

检索分帧`Frame(domain, purpose)`沿用原协议：domain原始字节、8字节大端用途字节长度及用途原始字节依次拼接。KeyId不参与HKDF派生、HMAC协议域或索引扣减入；同主密钥、用途和原始值的摘要不会因密文增加标识改变。

索引计算为：

```text
HMAC-SHA256(
    IndexKey,
    Frame("field:index:v1:", purpose)
    | uint64BE(字段值字节长度)
    | 字段值原始字节
)
```

扣减出为64个小写十六进制字符、无前缀。固定协议域和长度分帧使用途与字段值的边界明确，扣减入中包含分隔符也不会按另一种拼接方式解释。相同密钥、用途及原始值的索引稳定，大小写、空白或Unicode表示变化均按不同扣减入处理。

管理员账号保持区分大小写及全平台唯一；管理员邮箱允许重复。其他用户账号、联系方式的唯一范围仍由业务设计，组件不创建索引或唯一约束。保存时在同一业务事务中同时更新密文及检索值，并按原version核对受影响行数，避免两者不一致。普通字段索引不能直接复用为验证码证明或密码失败计数键。

检索值保留相同扣减入之间的可比较性，属于受控索引，不向无权限调用方暴露。更换主密钥、派生标签或用途后索引随之改变，不能声明旧值仍可直接查到；当前不自动处理轮换。

## 使用范例

服务启动时使用部署配置创建实例，模型接收已构造实例。以下代码仅展示字段处理，不代替账号规则、事务或权限实现，未执行范例：

```go
package example

import "github.com/K7mQ2vR9/base-pkg/fieldcipher"

// ServiceConfig仅为结构示例，真实服务保留自己的其他配置字段。
type ServiceConfig struct {
    SensitiveFields fieldcipher.Config `json:",optional"` // 专用主密钥和对应标识配置，无默认值。
}

// InitFields由启动层调用，New内部优先读取约定环境变量；调用方必须处理错误并停止启动。
func InitFields(cfg ServiceConfig) (*fieldcipher.Cipher, error) {
    return fieldcipher.New(cfg.SensitiveFields)
}

// ProtectAccount由模型在完成账号扣减入校验后调用，随后同事务保存两个返回值。
func ProtectAccount(fields *fieldcipher.Cipher, account string) (string, string, error) {
    const purpose = "admin.account"
    encrypted, err := fields.Encrypt(purpose, account)
    if err != nil {
        return "", "", err
    }
    index, err := fields.Index(purpose, account)
    if err != nil {
        return "", "", err
    }
    return encrypted, index, nil
}

// ReadAccount由已校验读取权限的业务路径调用，不把解密值写入诊断日志。
func ReadAccount(fields *fieldcipher.Cipher, encrypted string) (string, error) {
    return fields.Decrypt("admin.account", encrypted)
}
```

查找时先按同一用途生成Index，再结合业务范围查询；取得密文后仍按该记录的真实归属及接口权限决定是否解密、脱敏或返回。API只组织授权响应，不直接操作数据库密文或改变模型的索引用途。

## 字段长度与错误

原值有n个字节、标识有k个ASCII字符时，密文长度为`len("field:v1:") + k + 1 + base64.RawStdEncoding.EncodedLen(n + 28)`。标识key001有6字节，64字节原值对应139字符密文，254字节原值对应392字符密文；使用最长32字节标识时分别为165及418字符。中文等原值按UTF-8字节计算。模型与迁移须明确容量，不静默截断；本组件不自动修改任何列。HMAC索引仍为64位小写十六进制字符串。

| 错误 | 含义 |
|---|---|
| ErrInvalidConfig | 所选密钥标识缺失或非法、主密钥缺失/编码/长度错误，或派生/初始化失败；可使用errors.Is判断，非法环境变量不回退配置 |
| ErrNotInitialized | nil或零值实例；只能经New构造 |
| ErrInvalidPurpose | 用途缺失、超256字节、非法UTF-8或含空白/控制字符 |
| ErrInvalidCiphertext | 标识缺失/不匹配、非规范格式或无法通过指定用途认证的密文，不返回部分明文 |
| ErrValueTooLarge | 超过GCM单次消息上限，业务仍须提前限制字段长度 |

随机源故障直接返回错误，不生成弱nonce、不返回原值。具体字段值、用途扣减入、密钥和密文不拼进错误；业务应将内部诊断映射为统一公开错误，不直接打印整包用户资料。

## 接入与当前状态

当前已实现含KeyId的首版v1、单主密钥组件、环境变量优先解析及协议说明，服务可通过SensitiveFields配置和New在启动层装配共享实例。组件本身不新增业务字段读写、数据库列、HMAC索引、真实密钥或数据转换；各服务实际装配及模型接入状态以对应业务项目文档为准。现有配置密文及接口响应加密接口保持各自用途。

业务接入时先确认各模型字段映射、容量、唯一范围和用途，服务启动初始化失败须返回错误，不降级明文；数据库结构操作单独授权。

2026-11-26按确认完成单主密钥改造，执行`gofmt -w fieldcipher/cipher.go`及源码/引用核对。使用此前Argon2id工具已加入的x/crypto v0.33.0中的HKDF，本轮不再修改依赖声明或校验和，也未下载依赖或执行tidy。未执行go test、go build、go vet、密钥/环境变量实验、范例或服务联调；未新增测试用例、测试脚本、缓存、真实密钥或临时产物，无本轮测试产物需要清理，原有测试保留。未提交、打标签或发布，不将文档范例视为已验证结果。


2026-12-03已完成KeyId源码开发：Config增加KeyId，环境变量优先且空/非法不回退；Encrypt/Decrypt使用四段首版v1及KeyId/purpose长度分帧认证，Index保留原派生和HMAC字节协议。已执行gofmt及源码引用核对，未执行测试、构建、go vet、范例、加解密或环境变量实验、服务联调、数据库操作、密文转换或发布；未新增测试用例/脚本/缓存，原有文件保留。业务服务实际配置本轮未改，启动时须补充KeyId或SENSITIVE_FIELDS_KEY_ID，组件初始化错误仍由服务停止启动；本说明不代表实际服务已经接入验证。
