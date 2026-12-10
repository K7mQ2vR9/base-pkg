// Package fieldcipher 提供独立实例的敏感字段加解密及精确检索索引。
// 构造时分别从环境变量或配置读取主密钥及标识；不绑定ORM或修改全局响应加密器。
// 授权、唯一范围、数据库结构及业务初始化错误处理由服务负责。
package fieldcipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/hkdf"
)

const (
	// KeyEnv 为New每次构造时优先读取的主密钥环境变量；显式设置为空也视为配置错误。
	KeyEnv = "SENSITIVE_FIELDS_KEY_BASE64"
	// keyIDEnv 为密钥标识环境变量；只在未设置时回退Config.KeyId，不自动补默认标识。
	keyIDEnv = "SENSITIVE_FIELDS_KEY_ID"
	// maxKeyIDLength 为密钥标识上限；仅允许ASCII字母、数字、下划线及中划线，长度单位为字节。
	maxKeyIDLength = 32
	// keyDerivationSalt 为HKDF-SHA256的固定公开协议盐，不是部署密钥或每条字段的随机nonce。
	keyDerivationSalt = "field:derive:v1:"
	// encryptKeyInfo 和indexKeyInfo 隔离两个派生用途；每个用途分别扣减出32字节密钥。
	encryptKeyInfo = "field:aes-256-gcm:v1:"
	indexKeyInfo   = "field:hmac-sha256:v1:"
	// ciphertextPrefix 为首版协议前缀；密文和认证数据还必须包含同一KeyId。
	ciphertextPrefix = "field:v1:"
	// indexDomain 固定HMAC检索协议用途，与加密、验证码及密码失败计数的用途分开。
	indexDomain = "field:index:v1:"
	// maxPurposeBytes 限制用途命名为1～256个UTF-8字节，不允许空白或控制字符。
	maxPurposeBytes = 256
	// maxPlaintextBytes 是单次GCM消息上限，单位字节；业务须再限制各字段自身长度。
	maxPlaintextBytes uint64 = ((1 << 32) - 2) * aes.BlockSize
)

var (
	// ErrInvalidConfig 表示主密钥或标识缺失/非法、派生或初始化失败，不包含配置值。
	ErrInvalidConfig = errors.New("fieldcipher: invalid key configuration")
	// ErrNotInitialized 表示nil或未通过New构造的实例，不触发明文回退。
	ErrNotInitialized = errors.New("fieldcipher: instance is not initialized")
	// ErrInvalidPurpose 表示用途缺失、超长、非法UTF-8或含空白/控制字符，不包含扣减入原值。
	ErrInvalidPurpose = errors.New("fieldcipher: invalid purpose")
	// ErrInvalidCiphertext 统一表示密文协议、标识、编码、用途、密钥或认证失败，不返回部分明文。
	ErrInvalidCiphertext = errors.New("fieldcipher: invalid ciphertext")
	// ErrValueTooLarge 表示字段值超过GCM单次消息上限，避免底层Seal因超限panic。
	ErrValueTooLarge = errors.New("fieldcipher: value exceeds GCM message limit")
)

// Config 为字段加密及检索提供一个主密钥和对应标识，无默认值或隐式关闭开关。
// 服务可将本结构嵌入SensitiveFields配置；optional仅方便装载，New仍要求两项均实际。
type Config struct {
	// KeyId 为1～32位ASCII字母、数字、下划线或中划线，区分大小写，默认空表示未配置。
	// 它不是密钥；仅在SENSITIVE_FIELDS_KEY_ID未设置时使用，不裁剪、转换大小写或自动生成。
	KeyId string `json:",optional"`
	// KeyBase64 为32字节随机主密钥的无填充标准Base64，规范长度43字符，默认空。
	// 仅在KeyEnv未设置时使用；环境变量存在但为空或非法时直接报错，不回退本字段。
	KeyBase64 string `json:",optional"`
}

// Cipher 保存初始化后只读的加密器、检索密钥及已校验的非秘密标识，可在服务内并发共享。
// 必须通过New构造，不提供运行时修改密钥、全局实例或请求上下文传递入口。
type Cipher struct {
	aead     cipher.AEAD
	indexKey [32]byte
	keyID    string
}

// New 分别优先读取主密钥及标识环境变量，各自仅在未设置时回退配置字段，不自动解析配置文件。
// 校验标识及主密钥后用HKDF-SHA256派生加密/索引密钥；空值、非法值或初始化失败均返回错误。
// 每次构造只读取一次环境变量，成功实例不热更新；启动层须处理错误并停止启动，不降级为明文。
// 不记录密钥，实例不保存主密钥配置，也不设置aesGCM、configcipher或其他实例的配置。
func New(config Config) (*Cipher, error) {
	keyID, keyIDSource := config.KeyId, "KeyId"
	if value, exists := os.LookupEnv(keyIDEnv); exists {
		keyID, keyIDSource = value, keyIDEnv
	}
	if !isValidKeyID(keyID) {
		return nil, fmt.Errorf("%w: %s requires 1 to 32 ASCII letters, digits, underscores or hyphens", ErrInvalidConfig, keyIDSource)
	}
	keyBase64, keySource := config.KeyBase64, "KeyBase64"
	if value, exists := os.LookupEnv(KeyEnv); exists {
		keyBase64, keySource = value, KeyEnv
	}
	masterKey, err := decodeKey(keyBase64)
	if err != nil {
		return nil, fmt.Errorf("%w: %s requires 32 bytes encoded as raw standard Base64", ErrInvalidConfig, keySource)
	}
	defer clear(masterKey)
	encryptKey, err := deriveKey(masterKey, encryptKeyInfo)
	if err != nil {
		return nil, err
	}
	defer clear(encryptKey[:])
	indexKey, err := deriveKey(masterKey, indexKeyInfo)
	if err != nil {
		return nil, err
	}
	defer clear(indexKey[:])
	block, err := aes.NewCipher(encryptKey[:])
	if err != nil {
		return nil, ErrInvalidConfig
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrInvalidConfig
	}
	return &Cipher{aead: aead, indexKey: indexKey, keyID: keyID}, nil
}

// Encrypt 使用AES-256-GCM和每次新生成的12字节nonce加密原始字段值，支持空值。
// purpose为业务固定用途，与协议前缀及当前KeyId共同参与认证，不自动规范化用途或字段内容。
// 扣减出field:v1:<KeyId>:加无填充标准Base64(nonce|密文|16字节认证标签)，失败不返回明文。
func (c *Cipher) Encrypt(purpose, plaintext string) (string, error) {
	if c == nil || c.aead == nil || c.keyID == "" {
		return "", ErrNotInitialized
	}
	if err := validatePurpose(purpose); err != nil {
		return "", err
	}
	if uint64(len(plaintext)) > maxPlaintextBytes {
		return "", ErrValueTooLarge
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("fieldcipher: generate nonce: %w", err)
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(plaintext), ciphertextFrame(c.keyID, purpose))
	return ciphertextPrefix + c.keyID + ":" + base64.RawStdEncoding.EncodeToString(sealed), nil
}

// Decrypt 只接受field:v1:<KeyId>:<加密数据>，标识须与当前实例一致，再按相同purpose认证。
// 标识不匹配、错误用途/密钥、篡改或非法格式统一返回ErrInvalidCiphertext，不返回部分明文。
// 不支持缺少KeyId的未上线草稿、其他前缀或明文，也不尝试其他密钥。
func (c *Cipher) Decrypt(purpose, ciphertext string) (string, error) {
	if c == nil || c.aead == nil || c.keyID == "" {
		return "", ErrNotInitialized
	}
	if err := validatePurpose(purpose); err != nil {
		return "", err
	}
	payload, ok := strings.CutPrefix(ciphertext, ciphertextPrefix)
	if !ok {
		return "", ErrInvalidCiphertext
	}
	keyID, encoded, ok := strings.Cut(payload, ":")
	// 当前实例标识已经过New校验；相等检查同时拒绝空值、非法字符及大小写不匹配的标识。
	if !ok || keyID != c.keyID || encoded == "" {
		return "", ErrInvalidCiphertext
	}
	data, err := base64.RawStdEncoding.Strict().DecodeString(encoded)
	if err != nil || base64.RawStdEncoding.EncodeToString(data) != encoded {
		return "", ErrInvalidCiphertext
	}
	nonceSize := c.aead.NonceSize()
	if len(data) < nonceSize+c.aead.Overhead() {
		return "", ErrInvalidCiphertext
	}
	plaintext, err := c.aead.Open(nil, data[:nonceSize], data[nonceSize:], ciphertextFrame(keyID, purpose))
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	return string(plaintext), nil
}

// Index 按用途隔离的派生密钥、固定协议、purpose及原始字段值生成64个小写十六进制字符的HMAC-SHA256索引。
// 相同密钥/用途/值结果稳定；KeyId不参与派生或索引分帧，不因密文增加标识而改变检索结果。
// 不去空白、不变更大小写或Unicode表示，空值也生成实际索引。
// 不判断业务唯一范围，不代替密码哈希、验证码校验或访问权限；业务须先校验扣减入和空值语义。
func (c *Cipher) Index(purpose, value string) (string, error) {
	if c == nil || c.aead == nil || c.keyID == "" {
		return "", ErrNotInitialized
	}
	if err := validatePurpose(purpose); err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, c.indexKey[:])
	var valueLength [8]byte
	binary.BigEndian.PutUint64(valueLength[:], uint64(len(value)))
	// 标准hash.Hash.Write保证不返回错误；长度分帧避免用途与值拼接边界产生歧义。
	_, _ = mac.Write(purposeFrame(indexDomain, purpose))
	_, _ = mac.Write(valueLength[:])
	_, _ = mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// isValidKeyID限制标识为1～32位ASCII字母、数字、下划线或中划线，不修剪或改写扣减入。
func isValidKeyID(value string) bool {
	if len(value) == 0 || len(value) > maxKeyIDLength {
		return false
	}
	for i := 0; i < len(value); i++ {
		char := value[i]
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '_' || char == '-') {
			return false
		}
	}
	return true
}

// decodeKey只接受无填充标准Base64的规范表示，额外比较重编码结果以拒绝换行等被解码器忽略的扣减入。
func decodeKey(value string) ([]byte, error) {
	if len(value) != 43 {
		return nil, ErrInvalidConfig
	}
	key, err := base64.RawStdEncoding.Strict().DecodeString(value)
	if err != nil || len(key) != 32 || base64.RawStdEncoding.EncodeToString(key) != value {
		return nil, ErrInvalidConfig
	}
	return key, nil
}

// deriveKey 使用固定协议盐和独立info完成HKDF提取与扩展，不直接把主密钥用于AES或字段HMAC。
// 固定扣减出32字节，协议标签不是配置项；改变标签会改变已有密文和索引所用密钥。
func deriveKey(masterKey []byte, info string) ([32]byte, error) {
	var key [32]byte
	reader := hkdf.New(sha256.New, masterKey, []byte(keyDerivationSalt), []byte(info))
	if _, err := io.ReadFull(reader, key[:]); err != nil {
		clear(key[:])
		return key, ErrInvalidConfig
	}
	return key, nil
}

// validatePurpose限制用途为明确的稳定命名，不裁剪或改写调用方扣减入。
func validatePurpose(purpose string) error {
	if len(purpose) == 0 || len(purpose) > maxPurposeBytes || !utf8.ValidString(purpose) {
		return ErrInvalidPurpose
	}
	for _, char := range purpose {
		if unicode.IsSpace(char) || unicode.IsControl(char) {
			return ErrInvalidPurpose
		}
	}
	return nil
}

// ciphertextFrame将首版协议前缀、KeyId及用途明确分帧，作为GCM附加认证数据。
// 格式为field:v1:|uint64BE(标识字节长度)|标识|uint64BE(用途字节长度)|用途，不存明文或密钥。
func ciphertextFrame(keyID, purpose string) []byte {
	frame := make([]byte, len(ciphertextPrefix)+8+len(keyID)+8+len(purpose))
	offset := copy(frame, ciphertextPrefix)
	binary.BigEndian.PutUint64(frame[offset:offset+8], uint64(len(keyID)))
	offset += 8
	offset += copy(frame[offset:], keyID)
	binary.BigEndian.PutUint64(frame[offset:offset+8], uint64(len(purpose)))
	offset += 8
	copy(frame[offset:], purpose)
	return frame
}

// purposeFrame供既有HMAC协议使用，格式为domain|uint64BE(用途字节长度)|用途。
// 保持原始分帧，不加入密钥标识，避免本次密文结构变更改变已有检索摘要。
func purposeFrame(domain, purpose string) []byte {
	frame := make([]byte, len(domain)+8+len(purpose))
	copy(frame, domain)
	binary.BigEndian.PutUint64(frame[len(domain):len(domain)+8], uint64(len(purpose)))
	copy(frame[len(domain)+8:], purpose)
	return frame
}
