package cpu

import "karin/internal/bus"

type Core struct {
	// registers
	X         [32]uint32
	Pc            uint32 

	// exceptions registers
	Mtvec         uint32
	Mepc          uint32 
	Mcause        uint32 
	Mtval         uint32

	// bus fabric that is connected to cpu
	BusFabric     bus.BusFabric
}


func (core Core) Cycle() {
	// fetch next instruction
// 	word, err := BusFabric.ReadU32();
// 	if (err != nil) {
// 		; // wrong read instruction 
		  // trap the core and handle exception
// 	}

	// execute instruction 
	// if it is read/write must use the BusFabric to execute read/write 

}


func executeInstruction() {
}

