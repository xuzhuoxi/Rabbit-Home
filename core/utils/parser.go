package utils

import (
	"fmt"

	"github.com/json-iterator/go"
	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/infra-go/cryptox"
)

// ParseHomeResponseInfo decodes Base64 JSON into HomeResponseInfo.
// ParseHomeResponseInfo 解析字节数据为 HomeResponseInfo。
func ParseHomeResponseInfo(bs []byte) (info *core.HomeResponseInfo, err error) {
	info = &core.HomeResponseInfo{}
	err = ParseDate(bs, info, nil)
	if nil != err {
		return nil, err
	}
	return info, nil
}

// SerializeHomeResponseInfo encodes HomeResponseInfo to Base64 JSON bytes.
// SerializeHomeResponseInfo 序列化 HomeResponseInfo 为字节数据。
func SerializeHomeResponseInfo(info core.HomeResponseInfo) []byte {
	rs, _ := SerializeData(info, nil)
	return rs
}

// ParseDate decodes Base64 JSON into data, optionally decrypting first.
// ParseDate 解析字节数据为结构体。
// bs: raw response body bytes (Base64 text).
// bs: 字节数据。
// data: destination struct pointer.
// data: 结果数据结构体，要求是引用。
// decryptCipher: optional decryptor applied after Base64 decode.
// decryptCipher: 解密处理器，如果存在则在转为 base 后进行解密。
func ParseDate(bs []byte, data interface{}, decryptCipher cryptox.IDecryptCipher) error {
	json, err := core.Base64Encoding.DecodeString(string(bs))
	if nil != err {
		return err
	}
	if nil != decryptCipher {
		json, err = decryptCipher.Decrypt(json)
		if nil != err {
			fmt.Println("2")
			return err
		}
	}
	err = jsoniter.Unmarshal(json, data)
	if nil != err {
		return err
	}
	return nil
}

// SerializeData marshals data to Base64 JSON bytes, optionally encrypting first.
// SerializeData 序列化数据为字节数据。
// data: value to marshal.
// data: 结构体数据。
// encryptCipher: optional encryptor applied before Base64 encode.
// encryptCipher: 加密处理器，如果存在则在转为 base 前进行加密。
func SerializeData(data interface{}, encryptCipher cryptox.IEncryptCipher) ([]byte, error) {
	json, err := jsoniter.Marshal(data)
	if nil != err {
		return nil, err
	}
	if nil != encryptCipher {
		json, err = encryptCipher.Encrypt(json)
		if nil != err {
			return nil, err
		}
	}
	base64Data := core.Base64Encoding.EncodeToString(json)
	return []byte(base64Data), nil
}
