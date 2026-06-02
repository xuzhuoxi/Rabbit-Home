package utils

import (
	"strconv"

	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/infra-go/cryptox/asymmetric"
	"github.com/xuzhuoxi/infra-go/cryptox/key"
	"github.com/xuzhuoxi/infra-go/timex"
)

// LoadPublicCipher loads an RSA public key cipher from path for keyType.
// LoadPublicCipher 从路径加载公钥并返回 RSA 公钥处理器。
func LoadPublicCipher(path string, keyType string) (asymmetric.IRSAPublicCipher, error) {
	var publicCipher asymmetric.IRSAPublicCipher
	var err error
	if keyType == core.KeyTypePem {
		publicCipher, err = asymmetric.LoadPublicCipherPEM(path)
	} else if keyType == core.KeyTypeRSA {
		publicCipher, err = asymmetric.LoadPublicCipherRSA(path)
	} else if keyType == core.KeyTypeSSH {
		publicCipher, err = asymmetric.LoadPublicCipherSSH(path)
	}
	if nil != err {
		return nil, err
	}
	return publicCipher, nil
}

// LoadPrivateCipher loads an RSA private key cipher from path for keyType.
// LoadPrivateCipher 从路径加载私钥并返回 RSA 私钥处理器。
func LoadPrivateCipher(path string, keyType string) (asymmetric.IRSAPrivateCipher, error) {
	var privateCipher asymmetric.IRSAPrivateCipher
	var err error
	if keyType == core.KeyTypePem {
		privateCipher, err = asymmetric.LoadPrivateCipherPEM(path)
	} else if keyType == core.KeyTypeRSA || keyType == core.KeyTypeSSH {
		privateCipher, err = asymmetric.LoadPrivateCipherRSA(path)
	}
	if nil != err {
		return nil, err
	}
	return privateCipher, nil
}

// DeriveRandomKey32 derives a 32-byte session key from shareKey and privateData.
// DeriveRandomKey32 派生随机 32 字节密钥。
// Algorithm: PBKDF2 over shareKey+privateData+current timestamp.
// 算法：1. passphrase 为 shareKey + privateData + 当前时间戳；2. 使用 key.DeriveKeyPbkdf2 默认参数派生 32 字节密钥。
func DeriveRandomKey32(shareKey string, privateData string) []byte {
	now := int64(timex.NowDuration1970())
	buf := make([]byte, 0, 20) // 预留最多 20 字节（int64 最大长度）
	buf = strconv.AppendInt(buf, now, 10)
	passphrase := append(append([]byte(shareKey), []byte(privateData)...), buf...)
	return key.DeriveKeyPbkdf2Default(passphrase)
}
