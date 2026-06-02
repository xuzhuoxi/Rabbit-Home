package home

import (
	"io/fs"
	"sync"

	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/Rabbit-Home/core/utils"
	"github.com/xuzhuoxi/infra-go/cryptox/asymmetric"
	"github.com/xuzhuoxi/infra-go/filex"
	"github.com/xuzhuoxi/infra-go/logx"
)

// NewRabbitHomeKeys creates an empty key manager using GlobalLogger.
// NewRabbitHomeKeys 使用 GlobalLogger 创建空的密钥管理器。
func NewRabbitHomeKeys() *RabbitHomeKeys {
	return &RabbitHomeKeys{
		logger:                 GlobalLogger,
		defaultId2PublicCipher: make(map[string]asymmetric.IRSAPublicCipher),
		defaultPublicCiphers:   make([]asymmetric.IRSAPublicCipher, 0),
	}
}

// RabbitHomeKeys loads and verifies RSA keys for link and route flows.
// RabbitHomeKeys 为注册与路由流程加载并校验 RSA 密钥。
type RabbitHomeKeys struct {
	logger logx.ILogger

	selfPrivateCipher      asymmetric.IRSAPrivateCipher           // 自身私钥的处理器
	defaultPublicCiphers   []asymmetric.IRSAPublicCipher          // 预存公钥的处理器
	defaultId2PublicCipher map[string]asymmetric.IRSAPublicCipher // 预存公钥处理器的映射

	verifyLock sync.RWMutex // 验签处理并发锁
}

// PrivateCipher returns the Rabbit-Home RSA private cipher for external queries.
// PrivateCipher 返回专属于当前 Rabbit-Home 程序的 RSA 私钥处理器。
func (o *RabbitHomeKeys) PrivateCipher() asymmetric.IRSAPrivateCipher {
	return o.selfPrivateCipher
}

// LoadInternalDefaultPublicKeys walks KeysPath and loads trusted public keys.
// LoadInternalDefaultPublicKeys 遍历配置目录并加载预设公钥文件。
func (o *RabbitHomeKeys) LoadInternalDefaultPublicKeys() {
	o.defaultId2PublicCipher = make(map[string]asymmetric.IRSAPublicCipher)
	kv := GlobalHomeConfig.InternalVerifier.KeyVerifier
	fixPath := filex.FixDirPath(kv.KeysPath)
	_ = filex.WalkAllFiles(fixPath, func(path string, info fs.FileInfo, err error) error {
		if nil != err {
			return nil
		}
		publicCipher, err1 := utils.LoadPublicCipher(path, kv.KeyType)
		if nil != err1 {
			o.logger.Warnln("[RabbitHomeKeys.LoadInternalDefaultPublicKeys]", err1, path)
			return nil
		}
		o.defaultPublicCiphers = append(o.defaultPublicCiphers, publicCipher)
		o.logger.Infoln("[RabbitHomeKeys.LoadInternalDefaultPublicKeys] suc at", path)
		return nil
	})
}

// LoadSelfPrivateKey loads the home server's RSA private key for external decryption.
// LoadSelfPrivateKey 加载当前程序专用的 RSA 私钥。
func (o *RabbitHomeKeys) LoadSelfPrivateKey() {
	kv := GlobalHomeConfig.ExternalVerifier.KeyVerifier
	fixPath := filex.FixFilePath(kv.KeyPath)
	privateCipher, err1 := utils.LoadPrivateCipher(fixPath, kv.KeyType)
	if nil != err1 {
		o.logger.Warnln("[RabbitHomeKeys.LoadInternalDefaultPublicKeys]", err1, kv.KeyPath)
		return
	}
	o.selfPrivateCipher = privateCipher
	o.logger.Infoln("[RabbitHomeKeys.LoadSelfPrivateKey] suc at", fixPath)
}

// VerifyLinkSign verifies LinkInfo and returns the matched public cipher and session key.
// VerifyLinkSign 对连接信息进行验签并返回匹配的公钥处理器与会话密钥。
func (o *RabbitHomeKeys) VerifyLinkSign(linkInfo *core.LinkInfo) (rsaPublicCipher asymmetric.IRSAPublicCipher, SK []byte, pass bool) {
	o.verifyLock.Lock()
	defer o.verifyLock.Unlock()
	original := linkInfo.OriginalSignData()
	if rsaPublicCipher, pass = o.verifyFromDefault(original, linkInfo.Id, linkInfo.Signature); pass {
		o.defaultId2PublicCipher[linkInfo.Id] = rsaPublicCipher
		goto Pass
	}
	if GlobalHomeConfig.InternalVerifier.KeyVerifier.HotKeysEnable {
		if rsaPublicCipher, pass = o.verifyFromHot(original, linkInfo.Signature); pass {
			goto Pass
		}
	}
	return nil, nil, false
Pass:
	SK = utils.DeriveRandomKey32(GlobalHomeConfig.InternalVerifier.KeyVerifier.Share, linkInfo.Id)
	return rsaPublicCipher, SK, pass
}

// VerifyUnlinkSign verifies UnlinkInfo and returns the matched public cipher.
// VerifyUnlinkSign 对断开连接信息进行验签并返回匹配的公钥处理器。
func (o *RabbitHomeKeys) VerifyUnlinkSign(unlinkInfo *core.UnlinkInfo) (rsaPublicCipher asymmetric.IRSAPublicCipher, pass bool) {
	o.verifyLock.Lock()
	defer o.verifyLock.Unlock()

	original := unlinkInfo.OriginalSignData()
	if rsaPublicCipher, pass = o.verifyFromDefault(original, unlinkInfo.Id, unlinkInfo.Signature); pass {
		delete(o.defaultId2PublicCipher, unlinkInfo.Id)
		goto Pass
	}
	if GlobalHomeConfig.InternalVerifier.KeyVerifier.HotKeysEnable {
		if rsaPublicCipher, pass = o.verifyFromHot(original, unlinkInfo.Id); pass {
			goto Pass
		}
	}
	return nil, false
Pass:
	return rsaPublicCipher, pass
}

func (o *RabbitHomeKeys) verifyFromDefault(original []byte, id string, signature string) (rsaPublicCipher asymmetric.IRSAPublicCipher, pass bool) {
	if defaultCipher, ok := o.defaultId2PublicCipher[id]; ok {
		pass, _ = defaultCipher.VerifySignBase64(original, signature, core.Base64Encoding)
		if pass {
			return defaultCipher, pass
		}
	}
	for _, cipher := range o.defaultPublicCiphers {
		pass, _ = cipher.VerifySignBase64(original, signature, core.Base64Encoding)
		if pass {
			return cipher, pass
		}
	}
	return nil, false
}
func (o *RabbitHomeKeys) verifyFromHot(original []byte, signature string) (rsaPublicCipher asymmetric.IRSAPublicCipher, pass bool) {
	kv := GlobalHomeConfig.InternalVerifier.KeyVerifier
	if !kv.HotKeysEnable {
		return nil, false
	}
	hotPath := filex.FixDirPath(kv.HotKeysPath)
	var paths []string
	_ = filex.WalkAllFiles(hotPath, func(path string, info fs.FileInfo, err error) error {
		paths = append(paths, path)
		return nil
	})
	for _, path := range paths {
		publicCipher, err1 := utils.LoadPublicCipher(path, kv.KeyType)
		if nil != err1 {
			continue
		}
		pass, _ = publicCipher.VerifySignBase64(original, signature, core.Base64Encoding)
		if pass {
			return publicCipher, true
		}
	}
	return nil, false
}
