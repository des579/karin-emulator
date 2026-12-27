package bus

import "errors"

// consts
const (
	ROM_Offset uint8       = 0x00
	XIP_Offset uint8       = 0x10
	SRAM_Offset uint8      = 0x20
	APB_Offset uint8 	   = 0x40
	AHB_Offset uint8       = 0x50
	SIO_Offset uint8 	   = 0xd0
)

// variables
var ErrWrongAddress error = errors.New("No such address found")
var ErrBusFault error = errors.New("Bus fault error")
var ErrAddrNotAligned error = errors.New("Address is not aligned")

type BusFabric interface {
	WriteU32(addr uint32, word uint32) (error)
	ReadU32(addr uint32) (uint32, error)
	WriteU16(addr uint32, word uint32) (error)
	ReadU16(addr uint32) (uint16, error)
	WriteU8(addr uint32, word uint32) (error)
	ReadU8(addr uint32) (uint8, error)
}

type Bus struct {
	AddressMap map[uint8]bool
}

func (bus *Bus) init() {
	bus.AddressMap = make(map[uint8]bool)
	bus.AddressMap[ROM_Offset] = true
	bus.AddressMap[SRAM_Offset] = true
	bus.AddressMap[XIP_Offset] = true
	bus.AddressMap[APB_Offset] = true
	bus.AddressMap[AHB_Offset] = true
	bus.AddressMap[SIO_Offset] = true
}

func (bus Bus) WriteU32(addr uint32, word uint32) error {
	if !isAligned(addr, 4) {
		return ErrAddrNotAligned
	}

	var busOffset uint8 = uint8((addr >> 24) & 0xF0)
	if !bus.AddressMap[busOffset] {
		return ErrBusFault
	}

	return nil
}

func (bus Bus) ReadU32(addr uint32) (uint32, error) {
	if !isAligned(addr, 4) {
		return 0, ErrAddrNotAligned
	}

	var busOffset uint8 = uint8((addr >> 24) & 0xF0)
	if !bus.AddressMap[busOffset] {
		return 0, ErrBusFault
	}

	return 0, nil
}	

// TODO: all of these
func (bus Bus) WriteU16(addr uint32, word uint32) (error) {
	return nil
}

func (bus Bus) ReadU16(addr uint32) (uint16, error) {
	return 0, nil
}

func (bus Bus) WriteU8(addr uint32, word uint32) (error) {
	return nil
}

func (bus Bus) ReadU8(addr uint32) (uint8, error) {
	return 0, nil
}


// ---------- helpers ---------------

func isAligned(address uint32, allignOffset uint32) (bool) {
	return (address % allignOffset) == 0
}

