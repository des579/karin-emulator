package bus

import (
	"karin/internal/types"
)

type Bus interface {
	WriteCall(addr types.Addr, data []uint8) (error)
	ReadCall(addr types.Addr, amount uint8) ([]uint8, error)
}

