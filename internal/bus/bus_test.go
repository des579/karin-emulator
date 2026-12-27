package bus

import (
	"fmt"
	"testing"
)

// -------- ROM (0x00000000 - 0x00007FFF, 32 KB) ---------

func TestROM(t *testing.T) {
	b := newTestBus()

	cases := []struct {
		name string
		addr uint32
	}{
		{"Start", 0x00000000},
		{"End", 0x00007FFC},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testROFault(t, b, tc.addr, 0xA55A5AA5)
		})
	}
}

// -------- XIP (CS0 / CS1 cached + uncached mirrors) ---------
// Note: Matches your reset write-error contract (WRITABLE_M0/M1 = 0 at reset).
// On real RP2350 silicon, locked XIP writes are downgraded to cache-allocating
// reads rather than raising a bus fault.

func TestXIP(t *testing.T) {
	b := newTestBus()

	cases := []struct {
		name string
		addr uint32
	}{
		{"CachedM0Start", 0x10000000},
		{"CachedM0End", 0x10FFFFFC},
		{"CachedM1Start", 0x11000000},
		{"UncachedM0Start", 0x14000000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			testROFault(t, b, tc.addr, 0xA55A5AA5)
		})
	}
}

// -------- SRAM (520 KB: striped SRAM0-7, scratch SRAM8-9, non-striped alias) ---------

func TestSRAM(t *testing.T) {
	t.Run("Striped", func(t *testing.T) {
		b := newTestBus()
		for _, tc := range []struct {
			name string
			addr uint32
		}{
			{"SRAM0Start", 0x20000000},
			{"SRAM7End", 0x2007FFFC},
		} {
			t.Run(tc.name, func(t *testing.T) {
				testRW(t, b, tc.addr, 0xA55A5AA5)
				testSubwordRAM(t, b, tc.addr)
			})
		}
	})

	t.Run("Scratch", func(t *testing.T) {
		b := newTestBus()
		for _, tc := range []struct {
			name string
			addr uint32
		}{
			{"SRAM8Start", 0x20080000},
			{"SRAM9End", 0x20081FFC},
		} {
			t.Run(tc.name, func(t *testing.T) {
				testRW(t, b, tc.addr, 0x5AA5A55A)
				testSubwordRAM(t, b, tc.addr)
			})
		}
	})

	t.Run("NonStripedAlias", func(t *testing.T) {
		b := newTestBus()
		for _, tc := range []struct {
			name string
			addr uint32
		}{
			{"SRAM0Start", 0x21000000},
			{"SRAM7End", 0x2107FFFC},
		} {
			t.Run(tc.name, func(t *testing.T) {
				testRW(t, b, tc.addr, 0xCAFEBABE)
				testSubwordRAM(t, b, tc.addr)
			})
		}
	})

	t.Run("DistinctWords", func(t *testing.T) {
		b := newTestBus()
		entries := []struct {
			addr uint32
			val  uint32
		}{
			{0x20000000, 0x11111111},
			{0x20000004, 0x22222222},
			{0x20080000, 0x33333333},
			{0x20081FFC, 0x44444444},
		}
		for _, e := range entries {
			assertWriteU32OK(t, b, e.addr, e.val)
		}
		for _, e := range entries {
			if got := assertReadU32OK(t, b, e.addr); got != e.val {
				t.Errorf("ReadU32(0x%08X): got 0x%08X, want 0x%08X", e.addr, got, e.val)
			}
		}
	})

	t.Run("AliasConsistency", func(t *testing.T) {
		b := newTestBus()
		pairs := []struct {
			name       string
			striped    uint32
			nonStriped uint32
			val        uint32
		}{
			{"SRAM0Word0", 0x20000000, 0x21000000, 0xDEADBEEF},
			{"SRAM1Word0", 0x20000004, 0x21010000, 0xFEEDFACE},
			{"SRAM7LastWord", 0x2007FFFC, 0x2107FFFC, 0x0BADF00D},
		}
		for _, p := range pairs {
			t.Run(p.name, func(t *testing.T) {
				assertWriteU32OK(t, b, p.striped, p.val)
				if got := assertReadU32OK(t, b, p.nonStriped); got != p.val {
					t.Errorf("wrote 0x%08X to striped 0x%08X, non-striped 0x%08X read 0x%08X",
						p.val, p.striped, p.nonStriped, got)
				}
				inv := ^p.val
				assertWriteU32OK(t, b, p.nonStriped, inv)
				if got := assertReadU32OK(t, b, p.striped); got != inv {
					t.Errorf("wrote 0x%08X to non-striped 0x%08X, striped 0x%08X read 0x%08X",
						inv, p.nonStriped, p.striped, got)
				}
			})
		}
	})
}

// -------- APB Peripherals (0x40000000+) ---------

func TestSYSINFO(t *testing.T) {
	b := newTestBus()
	t.Run("CHIP_ID", func(t *testing.T) {
		testROIgnored(t, b, 0x40000000, 0xA55A5AA5)
	})
}

func TestWATCHDOG(t *testing.T) {
	b := newTestBus()
	t.Run("SCRATCH0", func(t *testing.T) {
		testRW(t, b, 0x400D800C, 0xA55A5AA5)
	})
}

func TestBOOTRAM(t *testing.T) {
	b := newTestBus()
	t.Run("Start", func(t *testing.T) {
		testRW(t, b, 0x400E0000, 0xA55A5AA5)
	})
}

func TestOTPData(t *testing.T) {
	b := newTestBus()

	cases := []struct {
		name string
		addr uint32
	}{
		{"ECC", 0x40130000},
		{"Raw", 0x40134000},
		{"GuardedECC", 0x40138000},
		{"GuardedRaw", 0x4013C000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Writes to OTP_DATA aliases must always return a bus fault.
			// Reads depend on OTP USR.DCTRL and page lock state; add read checks
			// once OTP backing registers are wired up.
			t.Run("WriteU32", func(t *testing.T) {
				assertWriteU32Err(t, b, tc.addr, 0xA55A5AA5)
			})
			if w8, ok := any(b).(u8Writer); ok {
				t.Run("WriteU8", func(t *testing.T) {
					if err := w8.WriteU8(tc.addr, 0x5A); err == nil {
						t.Errorf("WriteU8(0x%08X) expected error, got nil", tc.addr)
					}
				})
			}
			if w16, ok := any(b).(u16Writer); ok {
				t.Run("WriteU16", func(t *testing.T) {
					if err := w16.WriteU16(tc.addr, 0x5AA5); err == nil {
						t.Errorf("WriteU16(0x%08X) expected error, got nil", tc.addr)
					}
				})
			}
		})
	}
}

func TestAtomicAliases(t *testing.T) {
	b := newTestBus()
	const (
		base = 0x400D800C // WATCHDOG.SCRATCH0 (+0x0000 RW)
		xorA = base + 0x1000
		setA = base + 0x2000
		clrA = base + 0x3000
	)

	assertWriteU32OK(t, b, base, 0x000000F0)
	if got := assertReadU32OK(t, b, base); got != 0x000000F0 {
		t.Fatalf("RW base read: got 0x%08X, want 0x000000F0", got)
	}

	t.Run("SET", func(t *testing.T) {
		assertWriteU32OK(t, b, setA, 0x0000000F)
		if got := assertReadU32OK(t, b, base); got != 0x000000FF {
			t.Errorf("after SET 0x0F: got 0x%08X, want 0x000000FF", got)
		}
	})

	t.Run("CLR", func(t *testing.T) {
		assertWriteU32OK(t, b, clrA, 0x000000AA)
		if got := assertReadU32OK(t, b, base); got != 0x00000055 {
			t.Errorf("after CLR 0xAA: got 0x%08X, want 0x00000055", got)
		}
	})

	t.Run("XOR", func(t *testing.T) {
		assertWriteU32OK(t, b, xorA, 0x000000FF)
		if got := assertReadU32OK(t, b, base); got != 0x000000AA {
			t.Errorf("after XOR 0xFF: got 0x%08X, want 0x000000AA", got)
		}
	})
}

// -------- AHB5 Peripherals (0x50000000+) ---------

func TestDMA(t *testing.T) {
	b := newTestBus()
	t.Run("CH0_READ_ADDR", func(t *testing.T) {
		testRW(t, b, 0x50000000, 0xA55A5AA5)
	})
}

func TestUSBCTRLDPRAM(t *testing.T) {
	b := newTestBus()
	t.Run("Start", func(t *testing.T) {
		testRW(t, b, 0x50100000, 0xA55A5AA5)
	})
}

func TestPIO0(t *testing.T) {
	b := newTestBus()
	t.Run("CTRL", func(t *testing.T) {
		// 0x0000000F covers SM_ENABLE[3:0] so it passes with or without reserved-bit masking.
		testRW(t, b, 0x50200000, 0x0000000F)
	})
}

// -------- SIO (core-local, 0xD0000000+) ---------

func TestSIO(t *testing.T) {
	b := newTestBus()

	t.Run("CPUID", func(t *testing.T) {
		testROIgnored(t, b, 0xD0000000, 0xA55A5AA5)
	})

	t.Run("GPIO_OUT", func(t *testing.T) {
		// Fits within 30 bits (safe for both RP2350A 30-pin and RP2350B 48-pin masking).
		testRW(t, b, 0xD0000010, 0x155A5A55)
	})
}

// -------- Alignment & Unmapped Address Space ---------

func TestUnaligned(t *testing.T) {
	b := newTestBus()

	u32Addrs := []uint32{
		0x20000001,
		0x20000002,
		0x20000003,
		0x20081FFE,
		0x400D8001,
		0x50000002,
		0xD0000011,
	}
	for _, addr := range u32Addrs {
		t.Run(fmt.Sprintf("U32/0x%08X", addr), func(t *testing.T) {
			t.Run("Read", func(t *testing.T) { assertReadU32Err(t, b, addr) })
			t.Run("Write", func(t *testing.T) { assertWriteU32Err(t, b, addr, 0xA55A5AA5) })
		})
	}

	// Only odd addresses are unaligned for U16; 0x...2 / 0x...E are valid 2-byte aligned U16 accesses.
	u16Addrs := []uint32{
		0x20000001,
		0x20000003,
		0x400D8001,
		0xD0000011,
	}
	r16, hasR16 := any(b).(u16Reader)
	w16, hasW16 := any(b).(u16Writer)
	if hasR16 || hasW16 {
		for _, addr := range u16Addrs {
			t.Run(fmt.Sprintf("U16/0x%08X", addr), func(t *testing.T) {
				if hasR16 {
					t.Run("Read", func(t *testing.T) {
						if got, err := r16.ReadU16(addr); err == nil {
							t.Errorf("ReadU16(0x%08X) expected error, got nil (val=0x%04X)", addr, got)
						}
					})
				}
				if hasW16 {
					t.Run("Write", func(t *testing.T) {
						if err := w16.WriteU16(addr, 0x5AA5); err == nil {
							t.Errorf("WriteU16(0x%08X) expected error, got nil", addr)
						}
					})
				}
			})
		}
	}
}

func TestUnmapped(t *testing.T) {
	b := newTestBus()

	cases := []struct {
		name string
		addr uint32
	}{
		{"PastROM", 0x00008000},
		{"BeforeXIP", 0x0FFFFFFC},
		{"PastSRAM", 0x20082000},
		{"PastNonStripedSRAM", 0x21080000},
		{"GapSRAMToAPB", 0x30000000},
		{"PastAPB", 0x40200000},
		{"PastAHB5", 0x51000000},
		{"GapAHB5ToSIO", 0x60000000},
		{"BeforeSIO", 0xC0000000},
		{"ArmPPBUnmappedOnRV32", 0xE0000000},
		{"TopOfSpace", 0xFFFFFFFC},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("ReadU32", func(t *testing.T) { assertReadU32Err(t, b, tc.addr) })
			t.Run("WriteU32", func(t *testing.T) { assertWriteU32Err(t, b, tc.addr, 0xA55A5AA5) })

			if r8, ok := any(b).(u8Reader); ok {
				t.Run("ReadU8", func(t *testing.T) {
					if got, err := r8.ReadU8(tc.addr); err == nil {
						t.Errorf("ReadU8(0x%08X) expected error, got nil (val=0x%02X)", tc.addr, got)
					}
				})
			}
			if w8, ok := any(b).(u8Writer); ok {
				t.Run("WriteU8", func(t *testing.T) {
					if err := w8.WriteU8(tc.addr, 0x5A); err == nil {
						t.Errorf("WriteU8(0x%08X) expected error, got nil", tc.addr)
					}
				})
			}
			if r16, ok := any(b).(u16Reader); ok {
				t.Run("ReadU16", func(t *testing.T) {
					if got, err := r16.ReadU16(tc.addr); err == nil {
						t.Errorf("ReadU16(0x%08X) expected error, got nil (val=0x%04X)", tc.addr, got)
					}
				})
			}
			if w16, ok := any(b).(u16Writer); ok {
				t.Run("WriteU16", func(t *testing.T) {
					if err := w16.WriteU16(tc.addr, 0x5AA5); err == nil {
						t.Errorf("WriteU16(0x%08X) expected error, got nil", tc.addr)
					}
				})
			}
		})
	}
}

// -------- helpers ---------

type u8Reader interface {
	ReadU8(addr uint32) (uint8, error)
}
type u8Writer interface {
	WriteU8(addr uint32, val uint8) error
}
type u16Reader interface {
	ReadU16(addr uint32) (uint16, error)
}
type u16Writer interface {
	WriteU16(addr uint32, val uint16) error
}

func newTestBus() *Bus {
	var b Bus
	b.init()
	return &b
}

func pickDifferent(before, pattern uint32) uint32 {
	if before == pattern {
		return 0
	}
	return pattern
}

func testRW(t *testing.T, b *Bus, addr, pattern uint32) {
	t.Helper()
	var before uint32
	if !t.Run("ReadU32Initial", func(t *testing.T) {
		before = assertReadU32OK(t, b, addr)
	}) {
		return
	}

	val := pickDifferent(before, pattern)
	t.Run("WriteReadU32", func(t *testing.T) {
		assertWriteU32OK(t, b, addr, val)
		if after := assertReadU32OK(t, b, addr); after != val {
			t.Errorf("WriteReadU32(0x%08X): wrote 0x%08X, read back 0x%08X", addr, val, after)
		}
	})
}

func testROIgnored(t *testing.T, b *Bus, addr, pattern uint32) {
	t.Helper()
	var before uint32
	if !t.Run("ReadU32", func(t *testing.T) {
		before = assertReadU32OK(t, b, addr)
	}) {
		return
	}

	val := pickDifferent(before, pattern)
	t.Run("WriteU32Ignored", func(t *testing.T) {
		assertWriteU32OK(t, b, addr, val)
		if after := assertReadU32OK(t, b, addr); after != before {
			t.Errorf("WriteU32(0x%08X, 0x%08X) mutated RO register: before=0x%08X after=0x%08X",
				addr, val, before, after)
		}
	})
}

func testROFault(t *testing.T, b *Bus, addr, pattern uint32) {
	t.Helper()
	var before uint32
	if !t.Run("ReadU32", func(t *testing.T) {
		before = assertReadU32OK(t, b, addr)
	}) {
		return
	}

	val := pickDifferent(before, pattern)
	t.Run("WriteU32", func(t *testing.T) {
		assertWriteU32Err(t, b, addr, val)
		if after := assertReadU32OK(t, b, addr); after != before {
			t.Errorf("failed WriteU32(0x%08X, 0x%08X) modified memory: before=0x%08X after=0x%08X",
				addr, val, before, after)
		}
	})

	testSubwordROFault(t, b, addr, before)
}

func testSubwordRAM(t *testing.T, b *Bus, addr uint32) {
	t.Helper()

	r8, hasR8 := any(b).(u8Reader)
	w8, hasW8 := any(b).(u8Writer)
	r16, hasR16 := any(b).(u16Reader)
	w16, hasW16 := any(b).(u16Writer)

	if hasR8 || hasW8 || hasR16 || hasW16 {
		assertWriteU32OK(t, b, addr, 0x11223344)
	}

	if hasR8 {
		t.Run("ReadU8", func(t *testing.T) {
			want := [4]uint8{0x44, 0x33, 0x22, 0x11}
			for i, exp := range want {
				got, err := r8.ReadU8(addr + uint32(i))
				if err != nil {
					t.Fatalf("ReadU8(0x%08X) unexpected error: %v", addr+uint32(i), err)
				}
				if got != exp {
					t.Errorf("ReadU8(0x%08X): got 0x%02X, want 0x%02X", addr+uint32(i), got, exp)
				}
			}
		})
	}

	if hasW8 {
		t.Run("WriteU8", func(t *testing.T) {
			if err := w8.WriteU8(addr+1, 0xAA); err != nil {
				t.Fatalf("WriteU8(0x%08X, 0xAA) unexpected error: %v", addr+1, err)
			}
			if hasR8 {
				got, err := r8.ReadU8(addr + 1)
				if err != nil {
					t.Fatalf("ReadU8(0x%08X) unexpected error: %v", addr+1, err)
				}
				if got != 0xAA {
					t.Errorf("ReadU8(0x%08X): got 0x%02X, want 0xAA", addr+1, got)
				}
			}
			if word := assertReadU32OK(t, b, addr); word != 0x1122AA44 {
				t.Errorf("ReadU32(0x%08X) after WriteU8(+1, 0xAA): got 0x%08X, want 0x1122AA44", addr, word)
			}
		})
	}

	if hasR16 {
		t.Run("ReadU16", func(t *testing.T) {
			base := assertReadU32OK(t, b, addr)
			lo, err := r16.ReadU16(addr)
			if err != nil {
				t.Fatalf("ReadU16(0x%08X) unexpected error: %v", addr, err)
			}
			hi, err := r16.ReadU16(addr + 2)
			if err != nil {
				t.Fatalf("ReadU16(0x%08X) unexpected error: %v", addr+2, err)
			}
			if lo != uint16(base) || hi != uint16(base>>16) {
				t.Errorf("ReadU16(0x%08X): lo=0x%04X hi=0x%04X, want lo=0x%04X hi=0x%04X",
					addr, lo, hi, uint16(base), uint16(base>>16))
			}
		})
	}

	if hasW16 {
		t.Run("WriteU16", func(t *testing.T) {
			base := assertReadU32OK(t, b, addr)
			if err := w16.WriteU16(addr+2, 0xBEEF); err != nil {
				t.Fatalf("WriteU16(0x%08X, 0xBEEF) unexpected error: %v", addr+2, err)
			}
			if hasR16 {
				got, err := r16.ReadU16(addr + 2)
				if err != nil {
					t.Fatalf("ReadU16(0x%08X) unexpected error: %v", addr+2, err)
				}
				if got != 0xBEEF {
					t.Errorf("ReadU16(0x%08X): got 0x%04X, want 0xBEEF", addr+2, got)
				}
			}
			want := (base & 0x0000FFFF) | 0xBEEF0000
			if word := assertReadU32OK(t, b, addr); word != want {
				t.Errorf("ReadU32(0x%08X) after WriteU16(+2, 0xBEEF): got 0x%08X, want 0x%08X", addr, word, want)
			}
		})
	}
}

func testSubwordROFault(t *testing.T, b *Bus, addr, before uint32) {
	t.Helper()

	if r8, ok := any(b).(u8Reader); ok {
		t.Run("ReadU8", func(t *testing.T) {
			for i := uint32(0); i < 4; i++ {
				got, err := r8.ReadU8(addr + i)
				if err != nil {
					t.Fatalf("ReadU8(0x%08X) unexpected error: %v", addr+i, err)
				}
				exp := uint8(before >> (8 * i))
				if got != exp {
					t.Errorf("ReadU8(0x%08X): got 0x%02X, want 0x%02X", addr+i, got, exp)
				}
			}
		})
	}

	if w8, ok := any(b).(u8Writer); ok {
		t.Run("WriteU8", func(t *testing.T) {
			if err := w8.WriteU8(addr, ^uint8(before)); err == nil {
				t.Errorf("WriteU8(0x%08X) expected error, got nil", addr)
			}
			if after := assertReadU32OK(t, b, addr); after != before {
				t.Errorf("failed WriteU8(0x%08X) modified memory: before=0x%08X after=0x%08X", addr, before, after)
			}
		})
	}

	if r16, ok := any(b).(u16Reader); ok {
		t.Run("ReadU16", func(t *testing.T) {
			lo, err := r16.ReadU16(addr)
			if err != nil {
				t.Fatalf("ReadU16(0x%08X) unexpected error: %v", addr, err)
			}
			hi, err := r16.ReadU16(addr + 2)
			if err != nil {
				t.Fatalf("ReadU16(0x%08X) unexpected error: %v", addr+2, err)
			}
			if lo != uint16(before) || hi != uint16(before>>16) {
				t.Errorf("ReadU16(0x%08X): lo=0x%04X hi=0x%04X, want lo=0x%04X hi=0x%04X",
					addr, lo, hi, uint16(before), uint16(before>>16))
			}
		})
	}

	if w16, ok := any(b).(u16Writer); ok {
		t.Run("WriteU16", func(t *testing.T) {
			if err := w16.WriteU16(addr, ^uint16(before)); err == nil {
				t.Errorf("WriteU16(0x%08X) expected error, got nil", addr)
			}
			if after := assertReadU32OK(t, b, addr); after != before {
				t.Errorf("failed WriteU16(0x%08X) modified memory: before=0x%08X after=0x%08X", addr, before, after)
			}
		})
	}
}

func assertReadU32OK(t *testing.T, b *Bus, addr uint32) uint32 {
	t.Helper()
	got, err := b.ReadU32(addr)
	if err != nil {
		t.Fatalf("ReadU32(0x%08X) unexpected error: %v", addr, err)
	}
	return got
}

func assertReadU32Err(t *testing.T, b *Bus, addr uint32) {
	t.Helper()
	if got, err := b.ReadU32(addr); err == nil {
		t.Errorf("ReadU32(0x%08X) expected error, got nil (val=0x%08X)", addr, got)
	}
}

func assertWriteU32OK(t *testing.T, b *Bus, addr, val uint32) {
	t.Helper()
	if err := b.WriteU32(addr, val); err != nil {
		t.Fatalf("WriteU32(0x%08X, 0x%08X) unexpected error: %v", addr, val, err)
	}
}

func assertWriteU32Err(t *testing.T, b *Bus, addr, val uint32) {
	t.Helper()
	if err := b.WriteU32(addr, val); err == nil {
		t.Errorf("WriteU32(0x%08X, 0x%08X) expected error, got nil", addr, val)
	}
}

