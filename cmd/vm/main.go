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

	busFabric.RegisterBus(types.Addr(0), uint64(rom.Size), rom)

	busFabric.PrintMappings()

	var data []uint8
	var err error

	data, err = busFabric.ReadCall(types.Addr(0), 1)
	fmt.Println("reading 1 byte", data, err)

	data, err = busFabric.ReadCall(types.Addr(0), 2)
	fmt.Println("reading 2 byte", data, err)
	
	data, err = busFabric.ReadCall(types.Addr(0), 4)
	fmt.Println("reading 4 byte", data, err)
}
