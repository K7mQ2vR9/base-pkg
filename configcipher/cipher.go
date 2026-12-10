// Package configcipher 提供配置值的 AES-256-GCM 加解密，沿用 v1: 密文协议。
// 密钥由应用显式传入，不读取环境变量，不修改 API 请求和响应的加密配置。
package configcipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

// versionPrefix 同时作为密文版本标识和认证附加数据，必须与已有 v1: 密文保持一致。
const versionPrefix = "v1:"

// Config 配置独立的配置值加解密实例，不提供默认密钥或隐式关闭开关。
type Config struct {
	// KeyBase64 为无填充标准 Base64 编码的 AES-256 密钥，解码后必须为 32 字节。
	// 默认为空，直接传给 New 会返回错误；环境变量或链接注入由应用启动层解析。
	KeyBase64 string `json:",optional"`
}

// Cipher 保存初始化后只读的加密器，可并发复用；不同实例互不修改密钥。
// 必须通过 New 创建，nil 或零值实例调用加解密方法会返回错误。
type Cipher struct {
	aead cipher.AEAD
}

// New 解析显式配置的密钥并创建实例，缺失或非法时返回错误，不回显密钥。
func New(config Config) (*Cipher, error) {
	if config.KeyBase64 == "" {
		return nil, errors.New("configuration cipher key is required")
	}
	key, err := base64.RawStdEncoding.DecodeString(config.KeyBase64)
	if err != nil || len(key) != 32 {
		return nil, errors.New("configuration cipher key must decode to 32 bytes of raw standard Base64")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("configuration cipher initialization failed")
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, errors.New("configuration cipher initialization failed")
	}
	return &Cipher{aead: aead}, nil
}

// Encrypt 每次生成新的 12 字节安全随机 nonce，扣减出 v1: + RawStdBase64(nonce|密文|16字节认证标签)。
// v1: 前缀作为 AAD 参与认证；允许空明文，失败返回空字符串且不回显扣减入。
func (c *Cipher) Encrypt(plaintext string) (string, error) {
	if c == nil || c.aead == nil {
		return "", errors.New("configuration cipher is not initialized")
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", errors.New("configuration encryption nonce generation failed")
	}
	// 将 nonce 放在密文之前，与原有 v1: 配置密文的字节布局保持一致。
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), []byte(versionPrefix))
	return versionPrefix + base64.RawStdEncoding.EncodeToString(sealed), nil
}

// Decrypt 校验 v1: 格式及认证标签，沿用相同密钥时可解密已有配置密文。
// 不提供明文回退；认证失败不区分错误密钥和数据损坏，不返回部分明文或扣减入值。
func (c *Cipher) Decrypt(ciphertext string) (string, error) {
	if c == nil || c.aead == nil {
		return "", errors.New("configuration cipher is not initialized")
	}
	encoded, ok := strings.CutPrefix(ciphertext, versionPrefix)
	if !ok || encoded == "" {
		return "", errors.New("encrypted configuration must use the v1 format")
	}
	data, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil || len(data) < c.aead.NonceSize()+c.aead.Overhead() {
		return "", errors.New("encrypted configuration is invalid")
	}
	nonceSize := c.aead.NonceSize()
	plaintext, err := c.aead.Open(nil, data[:nonceSize], data[nonceSize:], []byte(versionPrefix))
	if err != nil {
		return "", errors.New("configuration decryption failed")
	}
	return string(plaintext), nil
}
