package memory

import (
	"karin/internal/types"
	"karin/internal/constants"
	"errors"
)

type ROM struct {
	S 				types.Size
	Memory 			[]byte
}

func (rom* ROM) Init() {
	rom.S = types.Size(32 * 1024) // 32 KB
	rom.Memory = make([]byte, uint32(rom.S))
}

func (rom *ROM) Size() (types.Size) {
	return rom.S
}

func (rom *ROM) WriteCall(addr types.Addr, data []byte) (error) {
	return errors.New(constants.ForbiddenOperation)
}

func (rom *ROM) ReadCall(addr types.Addr, amount uint8) ([]byte, error) {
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
	return rom.Memory[start:end], nil
}

