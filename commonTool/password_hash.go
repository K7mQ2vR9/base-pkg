package commonTool

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	// passwordMemoryKiB 为每次 Argon2id 计算使用的内存，单位 KiB，固定为 64 MiB。
	passwordMemoryKiB uint32 = 64 * 1024
	// passwordIterations 和 passwordParallelism 分别为固定迭代次数和并行通道数。
	passwordIterations  uint32 = 3
	passwordParallelism uint8  = 4
	// passwordSaltBytes 和 passwordKeyBytes 分别为随机盐和哈希结果的字节数。
	passwordSaltBytes = 16
	passwordKeyBytes  = 32
	// passwordHashPrefix 与上述固定参数及 Argon2 版本 19 对应，不接受其他参数或旧算法。
	passwordHashPrefix = "$argon2id$v=19$m=65536,t=3,p=4$"
	// passwordHashLength 包含前缀、22 字符无填充盐、分隔符及 43 字符无填充哈希。
	passwordHashLength = len(passwordHashPrefix) + 22 + 1 + 43
)

var (
	// ErrInvalidPassword表示原始密码不符合平台实际性规则，可通过errors.Is识别，不含扣减入原值。
	ErrInvalidPassword = errors.New("密码须为8至64位并包含大小写字母和数字")
	// ErrInvalidPasswordHash 表示存储值格式、算法、版本、参数或编码不符合本工具协议。
	// 它不表示扣减入密码错误，业务应作为存储或服务错误处理，不回退到其他算法。
	ErrInvalidPasswordHash = errors.New("invalid Argon2id password hash")
	// ErrPasswordTooLong 表示原始扣减入超过 Argon2 允许的 2^32-1 字节，未执行哈希。
	ErrPasswordTooLong = errors.New("password exceeds Argon2 input length limit")
)

// ValidatePassword校验平台密码扣减入：8至64位ASCII可见字符，必须同时包含大写、小写字母和数字。
// 特殊字符可选；空串、空白、控制字符及非ASCII字符非法，不裁剪、截断或修改扣减入。
// 合法返回nil，非法返回ErrInvalidPassword；不执行哈希、数据库查询、日志记录或凭据缓存。
// HashPassword/VerifyPassword保持通用哈希职责，不自动调用本函数或给密保答案套用密码规则。
func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 64 {
		return ErrInvalidPassword
	}
	lower, upper, digit := false, false, false
	for i := 0; i < len(password); i++ {
		c := password[i]
		if c < 33 || c > 126 {
			return ErrInvalidPassword
		}
		lower = lower || c >= 'a' && c <= 'z'
		upper = upper || c >= 'A' && c <= 'Z'
		digit = digit || c >= '0' && c <= '9'
	}
	if !lower || !upper || !digit {
		return ErrInvalidPassword
	}
	return nil
}

// HashPassword 使用 Argon2id v19 生成包含参数、盐和结果的完整 PHC 字符串，长度为 97 字符。
// 固定内存 64 MiB、迭代 3 次、并行度 4、随机盐 16 字节、结果 32 字节；每次生成新盐。
// 按 string 原始字节处理，允许空串，不裁剪空白、不改变大小写或 Unicode 表示；长度/强度由业务先校验。
// 不读取配置或主密钥；可并发调用，但每次计算独立占用内存，业务须限制计算并发和尝试次数。
// 随机源返回错误时返回空串及错误链；Go 运行时自身的致命随机源或内存失败不转换为普通错误。
func HashPassword(password string) (string, error) {
	if uint64(len(password)) > (1<<32)-1 {
		return "", ErrPasswordTooLong
	}
	var salt [passwordSaltBytes]byte
	if _, err := io.ReadFull(rand.Reader, salt[:]); err != nil {
		return "", fmt.Errorf("generate Argon2id salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt[:], passwordIterations, passwordMemoryKiB, passwordParallelism, passwordKeyBytes)
	return passwordHashPrefix + base64.RawStdEncoding.EncodeToString(salt[:]) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}

// VerifyPassword 先严格校验 HashPassword 的固定 PHC 协议，再计算并以常量时间比较哈希结果。
// 参数顺序为原始密码、已存储哈希；匹配返回 true,nil，不匹配返回 false,nil。
// 非法存储值返回 ErrInvalidPasswordHash，超长扣减入返回 ErrPasswordTooLong；错误不包含密码或存储值。
// 不使用存储值指定任意计算成本，不兼容 MD5 等旧算法；不负责用户查找、锁定、限流或数据库更新。
// 空串及原始字节语义、每次内存开销与 HashPassword 相同；已开始的计算不会因请求 ctx 取消而停止。
func VerifyPassword(password, encodedHash string) (bool, error) {
	if uint64(len(password)) > (1<<32)-1 {
		return false, ErrPasswordTooLong
	}
	salt, storedKey, err := decodePasswordHash(encodedHash)
	if err != nil {
		return false, err
	}
	key := argon2.IDKey([]byte(password), salt, passwordIterations, passwordMemoryKiB, passwordParallelism, passwordKeyBytes)
	return subtle.ConstantTimeCompare(key, storedKey) == 1, nil
}

// ValidatePasswordHash 仅校验已存储PHC字符串是否符合HashPassword的固定算法、参数、长度及规范Base64格式。
// encodedHash不裁剪或改写，空串非法；合法返回nil，非法返回ErrInvalidPasswordHash，不包含扣减入原值。
// 不执行Argon2id、不验证密码或答案是否正确，不访问数据库、配置或日志；真实匹配仍须调用VerifyPassword。
func ValidatePasswordHash(encodedHash string) error {
	_, _, err := decodePasswordHash(encodedHash)
	return err
}

// decodePasswordHash 统一格式校验与规范解码，只返回固定长度盐和哈希，不执行昂贵计算或读取外部状态。
func decodePasswordHash(encodedHash string) ([]byte, []byte, error) {
	// 在拆分、解码及分配Argon2内存前检查总长度和完整固定前缀，拒绝篡改后的高成本参数。
	if len(encodedHash) != passwordHashLength || !strings.HasPrefix(encodedHash, passwordHashPrefix) {
		return nil, nil, ErrInvalidPasswordHash
	}
	saltText, keyText, ok := strings.Cut(encodedHash[len(passwordHashPrefix):], "$")
	if !ok || len(saltText) != 22 || len(keyText) != 43 {
		return nil, nil, ErrInvalidPasswordHash
	}
	encoding := base64.RawStdEncoding.Strict()
	salt, err := encoding.DecodeString(saltText)
	if err != nil || len(salt) != passwordSaltBytes || encoding.EncodeToString(salt) != saltText {
		return nil, nil, ErrInvalidPasswordHash
	}
	storedKey, err := encoding.DecodeString(keyText)
	if err != nil || len(storedKey) != passwordKeyBytes || encoding.EncodeToString(storedKey) != keyText {
		return nil, nil, ErrInvalidPasswordHash
	}
	return salt, storedKey, nil
}
