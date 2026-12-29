package memory 

import (
	"karin/internal/types"
)

type Size interface {
	Size() (types.Size)
}

type Initializer interface {
	Init()
}

