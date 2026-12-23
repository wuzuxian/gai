package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
)

// MaskPlaceholder 凭证脱敏占位符, 前端回传含该占位符的值时表示未修改密钥
const MaskPlaceholder = "****"

// Crypto AES-GCM 加解密工具.
// 需要配置文件提供密钥, 属于有状态工具, 由 ServiceContext 注入.
type Crypto struct {
	key []byte
}

// NewCrypto 创建加解密工具, 密钥做 SHA-256 派生为 32 字节 (AES-256)
func NewCrypto(key string) (*Crypto, error) {
	if strings.TrimSpace(key) == "" {
		return nil, errors.New("crypto key is empty")
	}
	digest := sha256.Sum256([]byte(key))
	return &Crypto{key: digest[:]}, nil
}

// Encrypt 明文加密, 返回 base64 密文; 空串原样返回
func (c *Crypto) Encrypt(plaintext string) string {
	if plaintext == "" {
		return ""
	}
	block, err := aes.NewCipher(c.key)
	if err != nil {
		// 密钥长度在 NewCrypto 已固定为 32 字节, 此处仅为防御
		logx.Errorf("utils.Crypto new cipher failed: %v", err)
		return plaintext
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		logx.Errorf("utils.Crypto new gcm failed: %v", err)
		return plaintext
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		logx.Errorf("utils.Crypto read nonce failed: %v", err)
		return plaintext
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext)
}

// Decrypt base64 密文解密; 解密失败 (如存量明文) 时原样返回并记录日志
func (c *Crypto) Decrypt(ciphertext string) string {
	if ciphertext == "" {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return ciphertext
	}
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return ciphertext
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return ciphertext
	}
	if len(raw) < gcm.NonceSize() {
		return ciphertext
	}
	plaintext, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		// 兼容存量明文数据
		return ciphertext
	}
	return string(plaintext)
}

// IsMasked 判断值是否为脱敏占位 (更新接口回传时保留原密钥)
func (c *Crypto) IsMasked(s string) bool {
	return strings.Contains(s, MaskPlaceholder)
}

// Mask 凭证脱敏: 保留前4位 + ****
func (c *Crypto) Mask(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return MaskPlaceholder
	}
	return s[:4] + MaskPlaceholder
}
