package memory

import (
	"karin/internal/types"
	"karin/internal/constants"
	"errors"
)

type SRAM struct {
	S 			types.Size  	// full size of sram
	Data		[]byte
}

func (sram *SRAM) Init() {
	sram.S = types.Size(532480) // 520 kb
	sram.Data = make([]byte, uint32(sram.S))
}

func (sram *SRAM) Size() (types.Size) {
	return sram.S
}

func (sram *SRAM) WriteCall(addr types.Addr, data []byte) (error) {
	var dataLen int = len(data)
	if dataLen <= 0 || dataLen == 3 || dataLen > 4 {
		return errors.New(constants.AmountIsWrong)
	}

	if addr % types.Addr(dataLen) != 0 {
		return errors.New(constants.AddressNotAligned)
	}

	copy(sram.Data[uint32(addr):], data)
	return nil
}

func (sram *SRAM) ReadCall(addr types.Addr, amount uint8) ([]byte, error) {
	// amount of data can only be 1,2,4 bytes at a time
	if amount > 4 || amount == 3 || amount == 0 {
		return nil, errors.New(constants.AmountIsWrong)
	}

	// check for address not being alighned with the amount of data to read
	if addr % types.Addr(amount) != 0 {
		return nil, errors.New(constants.AddressNotAligned)
	}

	var start uint64 = uint64(addr)
	var end uint64 = start + uint64(amount)
	return sram.Data[start:end], nil
}

