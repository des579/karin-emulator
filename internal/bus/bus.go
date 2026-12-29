package bus

import (
	"karin/internal/types"
)

type Bus interface {
	WriteCall(addr types.Addr, data []byte) (error)
	ReadCall(addr types.Addr, amount uint8) ([]byte, error)
}

