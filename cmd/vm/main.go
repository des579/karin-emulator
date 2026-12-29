package main

import (
	"karin/internal/bus"
	"karin/internal/memory"
	"karin/internal/types"
	"fmt"
)

func main() {
	var busFabric bus.BusFabric 

	// memory stuff
	var rom memory.ROM
	rom.Init()

	var sram memory.SRAM 
	sram.Init()

	busFabric.RegisterBus(types.Addr(0), rom.Size(), &rom, "ROM")
	busFabric.RegisterBus(types.Addr(0x20000000), sram.Size(), &sram, "SRAM")

	busFabric.PrintMappings()

	ROMTmpTest(busFabric)
	SRAMTmpTest(busFabric)
}

func ROMTmpTest(busFabric bus.BusFabric) {
	var data []byte 
	var err error
	fmt.Println("Reading ROM")
	data, err = busFabric.ReadCall(types.Addr(0x00007fff), 1)
	fmt.Println("reading 1 byte", data, err)
	data, err = busFabric.ReadCall(types.Addr(0), 2)
	fmt.Println("reading 2 byte", data, err)
	data, err = busFabric.ReadCall(types.Addr(0), 4)
	fmt.Println("reading 4 byte", data, err)
	data, err = busFabric.ReadCall(types.Addr(0x00800000), 4)
	fmt.Println("reading 4 byte", data, err)
}

func SRAMTmpTest(busFabric bus.BusFabric) {
	fmt.Println("RW SRAM")

	var data []byte = []byte{10,10,20,20}
	var err error

	var addr types.Addr = types.Addr(0x20082000)
	err = busFabric.WriteCall(addr, data)
	fmt.Println("writing data", data, "to", addr, "error", err)

	addr = addr + 1
	data, err = busFabric.ReadCall(addr, 1)
	fmt.Println("reading 1 byte", data, "from", addr, "error", err)
}

