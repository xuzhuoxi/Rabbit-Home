package core

const (
	// KeyTypePem is the generic PEM key type (X.509 public, PKCS#8 private).
	// KeyTypePem 为通用 PEM 密钥类型（公钥 X.509，私钥 PKCS#8）。
	KeyTypePem = "pem"
	// KeyTypeRSA is the RSA-specific key type (PKCS#1 for both keys).
	// KeyTypeRSA 为 RSA 专用密钥类型（公钥与私钥均为 PKCS#1）。
	KeyTypeRSA = "rsa"
	// KeyTypeSSH is the SSH key type (OpenSSH public, PKCS#1 private).
	// KeyTypeSSH 为 SSH 密钥类型（公钥 OpenSSH，私钥 PKCS#1）。
	KeyTypeSSH = "ssh"
)
