package memory

import (
	"karin/internal/types"
	"karin/internal/constants"
	"errors"
	"fmt"
)

type ROM struct {
	Size 			uint16
	Memory 			[]uint8
}

func (rom* ROM) Init() {
	rom.Size = 32 * 1024 // 32 KB
	rom.Memory = make([]uint8, rom.Size)
}

func (rom ROM) WriteCall(addr types.Addr, data []uint8) (error) {
	return errors.New(constants.ForbiddenOperation)
}

func (rom ROM) ReadCall(addr types.Addr, amount uint8) ([]uint8, error) {
	fmt.Println("ROM ReadCall called on", addr, amount)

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

