package bus

import (
	"fmt"
	"errors"
	"karin/internal/types"
	"karin/internal/constants"
)

type BusMapping struct {
	Start			types.Addr
	End  			types.Addr // exclusive: covers [start, end)
	Bus  			Bus
}

type BusFabric struct {
	Mappings 		[]BusMapping	// mappings to other elements that are connected to BusFabric
}
	
func (bf *BusFabric) WriteCall(addr types.Addr, data []uint8) (error) {
	var busMapping *BusMapping = bf.GetBusMappingFor(addr)
	if busMapping == nil {
		return errors.New(constants.AddressNotFound)
	}
	return busMapping.Bus.WriteCall(addr - busMapping.Start, data)
}

func (bf *BusFabric) ReadCall(addr types.Addr, amount uint8) ([]uint8, error) {
	var busMapping *BusMapping = bf.GetBusMappingFor(addr)
	if busMapping == nil {
		return nil, errors.New(constants.AddressNotFound)
	}
	return busMapping.Bus.ReadCall(addr - busMapping.Start, amount)
}

func (bf *BusFabric) RegisterBus(addr types.Addr, addrRange uint64, bus Bus) (error) {
	if addrRange == 0 {
		return fmt.Errorf("address range cannot be zero")
	}

	// Calculate exclusive end address (and guard against uint64 overflow)
	var end types.Addr = addr + types.Addr(addrRange)
	if end < addr {
		return fmt.Errorf("address range overflows uint64: start=0x%x range=0x%x", addr, addrRange)
	}

	// Check for overlaps with existing buses
	var m *BusMapping = bf.GetBusMappingFor(addr)
	if m != nil {
		return fmt.Errorf(
			"address range [0x%x, 0x%x) overlaps with existing range [0x%x, 0x%x)",
			addr, end, m.Start, m.End,
		)
	}

	fmt.Println("registering new bus", addr, end)
	bf.Mappings = append(bf.Mappings, BusMapping{
		Start: addr,
		End:   end,
		Bus:   bus,
	})
	return nil
}

func (bf *BusFabric) GetBusMappingFor(addr types.Addr) (*BusMapping) {
	for _, m := range bf.Mappings {
		if addr >= m.Start && addr < m.End {
			return &m
		}
	}
	return nil
}

func (bf *BusFabric) GetBusFor(addr types.Addr) (*Bus) {
	for _, m := range bf.Mappings {
		if addr >= m.Start && addr < m.End {
			return &m.Bus
		}
	}
	return nil
}


func (bf* BusFabric) PrintMappings() {
	fmt.Println("------- BusFabric mappings -------")
	for i, m := range bf.Mappings {
		fmt.Printf("Mapping=%d start=%d end=%d\n", i, m.Start, m.End)
	}
	fmt.Println("----------------------------------")
}

