# 配置值加密与解密

导入路径为 `github.com/K7mQ2vR9/base-pkg/configcipher`。用于 MySQL DSN、Redis 密码等配置值，提供独立的 AES-256-GCM 实例；本组件尚未发布，不包含在 `v0.1.0` 中。

## 配置和接口

```go
type Config struct {
    KeyBase64 string `json:",optional"`
}

func New(config Config) (*Cipher, error)
func (c *Cipher) Encrypt(plaintext string) (string, error)
func (c *Cipher) Decrypt(ciphertext string) (string, error)
```

`KeyBase64` 必须为无填充标准 Base64，解码后恰好32字节。没有默认密钥，不读取环境变量或链接注入值；调用方在启动层解析密钥来源并显式传入。密钥缺失或非法时，New返回错误。

实例初始化后只读，可在多个调用间并发复用；不同实例不共享可变密钥。不提供全局加密器或请求上下文开关。nil和零值Cipher的加解密方法返回错误。

## 密文协议

```text
v1: + RawStdBase64(nonce | ciphertext | tag)
```

使用AES-256-GCM，nonce为12字节，认证标签为16字节；每次Encrypt从加密安全随机源生成新的nonce，字符串 `v1:` 同时作为版本前缀和AAD参与认证。支持空字符串加密，空值同样生成完整密文，不直接返回空字符串。

该布局沿用原配置密文协议；使用相同密钥时，已有v1:配置密文无需重新生成。Decrypt先校验格式及认证标签，成功后才返回完整明文；格式错误、密钥错误或密文损坏均返回错误及空结果，不回退为明文。错误信息不包含扣减入值、密钥或部分明文。

本协议与 `aesGCM` 的API请求/响应Base64URL协议不同，不能混用解密器。此包不自动识别配置字段或运行模式，不修改DSN、连接参数、Redis客户端或数据库表字段；是否解密由项目启动流程决定。

## 使用范例

以下函数演示调用入口，密钥和待处理值由调用方传入，不内置或打印凭证。实际项目可在启动时创建一次Cipher，供后续操作复用。

```go
package example

import "github.com/K7mQ2vR9/base-pkg/configcipher"

// EncryptValue 为配置生成v1:密文，返回值可交给部署配置管理流程。
func EncryptValue(keyBase64, plaintext string) (string, error) {
    c, err := configcipher.New(configcipher.Config{KeyBase64: keyBase64})
    if err != nil {
        return "", err
    }
    return c.Encrypt(plaintext)
}

// DecryptValue 在创建数据库或Redis资源前解密配置，错误交给启动流程处理。
func DecryptValue(keyBase64, ciphertext string) (string, error) {
    c, err := configcipher.New(configcipher.Config{KeyBase64: keyBase64})
    if err != nil {
        return "", err
    }
    return c.Decrypt(ciphertext)
}
```

配置可直接复用 `configcipher.Config`，例如项目字段 `ConfigCipher configcipher.Config`。应用显式选定要解密的字段，在配置副本中解密后传给 `dbM.NewSelectDb` 或 `dbM.NewRedisClient`，避免原配置中的密文被明文覆盖。不要把实际密钥或解密结果写入源码、示例和日志。

## 开发与验证状态

2026-11-24新增公共加解密组件及使用说明，并由auth-rpc启动层接入；仅执行Go文件格式化，按确认方案未执行构建、测试、范例或运行联调。未使用实际密钥或密文验证兼容性，兼容说明依据协议实现。没有新增测试文件、测试脚本、缓存或临时产物，无需清理；本次未发布新版本。
