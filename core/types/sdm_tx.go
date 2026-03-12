package types

import (
	"bytes"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/rlp"
)

const SdmTxType = 0x7D

// SdmTx is a synthetic OP Stack transaction used to carry SDM metadata.
type SdmTx struct {
	Data []byte
}

func (tx *SdmTx) copy() TxData {
	return &SdmTx{Data: common.CopyBytes(tx.Data)}
}

func (tx *SdmTx) txType() byte           { return SdmTxType }
func (tx *SdmTx) chainID() *big.Int      { return common.Big0 }
func (tx *SdmTx) accessList() AccessList { return nil }
func (tx *SdmTx) data() []byte           { return tx.Data }
func (tx *SdmTx) gas() uint64            { return 0 }
func (tx *SdmTx) gasFeeCap() *big.Int    { return new(big.Int) }
func (tx *SdmTx) gasTipCap() *big.Int    { return new(big.Int) }
func (tx *SdmTx) gasPrice() *big.Int     { return new(big.Int) }
func (tx *SdmTx) value() *big.Int        { return new(big.Int) }
func (tx *SdmTx) nonce() uint64          { return 0 }
func (tx *SdmTx) to() *common.Address    { return nil }
func (tx *SdmTx) isSystemTx() bool       { return false }

func (tx *SdmTx) effectiveGasPrice(dst *big.Int, baseFee *big.Int) *big.Int {
	return dst.Set(new(big.Int))
}

func (tx *SdmTx) effectiveNonce() *uint64 { return nil }

func (tx *SdmTx) sigHash(*big.Int) common.Hash {
	panic("sdm transaction cannot be signed")
}

func (tx *SdmTx) rawSignatureValues() (v, r, s *big.Int) {
	return common.Big0, common.Big0, common.Big0
}

func (tx *SdmTx) setSignatureValues(chainID, v, r, s *big.Int) {}

func (tx *SdmTx) encode(b *bytes.Buffer) error {
	return rlp.Encode(b, tx)
}

func (tx *SdmTx) decode(input []byte) error {
	return rlp.DecodeBytes(input, tx)
}
