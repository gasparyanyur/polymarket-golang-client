package signing

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gasparyanyur/polymarket-golang-client/signer"
)

const (
	clobDomainName = "ClobAuthDomain"
	clobVersion    = "1"
	msgToSign      = "This message attests that I control the given wallet"
)

// SignClobAuthMessage signs the CLOB auth EIP-712 message (timestamp + nonce) for L1 auth
func SignClobAuthMessage(s *signer.Signer, timestamp int64, nonce int) (string, error) {
	chainID := big.NewInt(int64(s.GetChainID()))
	domainSeparator := buildClobAuthDomainSeparator(chainID)
	structHash := hashClobAuthStruct(s.Address(), timestamp, nonce)
	digest := eip712Digest(domainSeparator, structHash)
	sigHex, err := s.Sign(digest)
	if err != nil {
		return "", err
	}
	return sigHex, nil
}

func buildClobAuthDomainSeparator(chainID *big.Int) []byte {
	typeHash := crypto.Keccak256Hash([]byte("EIP712Domain(string name,string version,uint256 chainId)"))
	nameHash := crypto.Keccak256Hash([]byte(clobDomainName))
	versionHash := crypto.Keccak256Hash([]byte(clobVersion))
	chainIDBytes := make([]byte, 32)
	chainID.FillBytes(chainIDBytes)
	return crypto.Keccak256Hash(
		typeHash.Bytes(),
		nameHash.Bytes(),
		versionHash.Bytes(),
		chainIDBytes,
	).Bytes()
}

// ClobAuth struct: address, timestamp (string), nonce (uint256), message (string)
func hashClobAuthStruct(address string, timestamp int64, nonce int) []byte {
	typeHash := crypto.Keccak256Hash([]byte("ClobAuth(address address,string timestamp,uint256 nonce,string message)"))
	addr := common.HexToAddress(address)
	timestampStr := big.NewInt(timestamp).String()
	nonceBig := big.NewInt(int64(nonce))
	tsHash := crypto.Keccak256Hash([]byte(timestampStr))
	msgHash := crypto.Keccak256Hash([]byte(msgToSign))

	nonceBytes := make([]byte, 32)
	nonceBig.FillBytes(nonceBytes)

	return crypto.Keccak256Hash(
		typeHash.Bytes(),
		common.LeftPadBytes(addr.Bytes(), 32),
		tsHash.Bytes(),
		nonceBytes,
		msgHash.Bytes(),
	).Bytes()
}

func eip712Digest(domainSeparator, structHash []byte) []byte {
	return crypto.Keccak256Hash(
		[]byte{0x19, 0x01},
		domainSeparator,
		structHash,
	).Bytes()
}

// Prepend0x adds 0x to a hex string if missing (for compatibility with Python prepend_zx)
func Prepend0x(s string) string {
	if len(s) >= 2 && (s[0] == '0' && (s[1] == 'x' || s[1] == 'X')) {
		return s
	}
	return "0x" + s
}
