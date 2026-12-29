package bus

import (
	"fmt"
	"errors"
	"karin/internal/types"
	"karin/internal/constants"
)

type BusMapping struct {
	Start			types.Addr
	End  			types.Addr 	// exclusive: covers [start, end)
	Bus  			Bus
	Name 			string 		// just a name of a mapping
}

type BusFabric struct {
	Mappings 		[]BusMapping	// mappings to other elements that are connected to BusFabric
}
	
func (bf *BusFabric) WriteCall(addr types.Addr, data []byte) (error) {
	var busMapping *BusMapping = bf.GetBusMappingFor(addr)
	if busMapping == nil {
		return errors.New(constants.AddressNotFound)
	}
	return busMapping.Bus.WriteCall(addr - busMapping.Start, data)
}

func (bf *BusFabric) ReadCall(addr types.Addr, amount uint8) ([]byte, error) {
	var busMapping *BusMapping = bf.GetBusMappingFor(addr)
	if busMapping == nil {
		return nil, errors.New(constants.AddressNotFound)
	}
	return busMapping.Bus.ReadCall(addr - busMapping.Start, amount)
}

func (bf *BusFabric) RegisterBus(addr types.Addr, size types.Size, bus Bus, name string) (error) {
	if size == 0 {
		return fmt.Errorf("address range cannot be zero")
	}

	// Calculate exclusive end address (and guard against uint64 overflow)
	var end types.Addr = addr + types.Addr(size)
	if end < addr {
		return fmt.Errorf("address range overflows: start=0x%x range=0x%x", addr, size)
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
		Name:  name,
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
	for _, m := range bf.Mappings {
		fmt.Printf("Name=%s start=0x%08X end=0x%08X\n", m.Name, m.Start, m.End-1)
	}
	fmt.Println("----------------------------------")
}

