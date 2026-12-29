package memory

import (
	"karin/internal/types"
)

type XIP struct {
	Size 			uint16
	Memory 			[]uint8
}

func (xip* XIP) Init() {
	xip.Size = 32 * 1024 // 32 KB
	xip.Memory = make([]uint8, xip.Size)
}


// TODO
func (xip XIP) WriteCall(addr types.Addr, data []uint8) (error) {
	return nil
}

// TODO
func (xip XIP) ReadCall(addr types.Addr, amount uint8) ([]uint8, error) {
	// amount of data can only be 1,2,4 bytes at a time
// 	if amount > 4 || amount == 3 || amount == 0 {
// 		return nil, errors.New(constants.AmountIsWrong)
// 	}
// 
// 	// check for address not being alighned with the amount of data to read
// 	if addr % types.Addr(amount) != 0 {
// 		return nil, errors.New(constants.AddressNotAligned)
// 	}
// 
// 	var start uint64 = uint64(addr)
// 	var end uint64 = start + uint64(amount)
// 	return xip.Memory[start:end], nil

	return nil, nil
}


