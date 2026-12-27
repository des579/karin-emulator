package cpu
// import "errors"

type Format uint8
type Opcode uint8

// instruction formats
const (
	FormatUnknown Format = iota
	FormatR
	FormatI
	FormatS
	FormatB
	FormatU
	FormatJ
)

// Opcode values
const (
	OpcodeOp      Opcode = 0b0110011 // R-type
	OpcodeJALR    Opcode = 0b1100111 // I-type
	OpcodeLoad    Opcode = 0b0000011 // I-type
	OpcodeMiscMem Opcode = 0b0001111 // I-type
	OpcodeOpImm   Opcode = 0b0010011 // I-type
	OpcodeSystem  Opcode = 0b1110011 // I-type
	OpcodeStore   Opcode = 0b0100011 // S-type
	OpcodeBranch  Opcode = 0b1100011 // B-type
	OpcodeAUIPC   Opcode = 0b0010111 // U-type
	OpcodeLUI     Opcode = 0b0110111 // U-type
	OpcodeJAL     Opcode = 0b1101111 // J-type
)

type InstructionFetcher struct {
	InstructionOpcodeMap       map[Opcode]Format
}

type Instruction struct {
	Raw           uint32
	Format        Format
	Opcode        Opcode
	Rd            uint8
	Rs1           uint8
	Rs2           uint8
	Funct3        uint8
	Funct7        uint8
	RawImm        uint32
}

func (fetcher InstructionFetcher) init() {
	fetcher.InstructionOpcodeMap = make(map[Opcode]Format)
	fetcher.InstructionOpcodeMap[OpcodeJAL] = FormatJ
	fetcher.InstructionOpcodeMap[OpcodeLUI] = FormatU
	fetcher.InstructionOpcodeMap[OpcodeAUIPC] = FormatU
	fetcher.InstructionOpcodeMap[OpcodeBranch] = FormatB
	fetcher.InstructionOpcodeMap[OpcodeStore] = FormatS
	fetcher.InstructionOpcodeMap[OpcodeSystem] = FormatI
	fetcher.InstructionOpcodeMap[OpcodeOpImm] = FormatI
	fetcher.InstructionOpcodeMap[OpcodeMiscMem] = FormatI
	fetcher.InstructionOpcodeMap[OpcodeLoad] = FormatI
	fetcher.InstructionOpcodeMap[OpcodeJALR] = FormatI
	fetcher.InstructionOpcodeMap[OpcodeOp] = FormatR
}

func GetFormatFromOp(opcode Opcode, fetcher InstructionFetcher) Format {
	var format Format = FormatUnknown 
	ftmp, ok := fetcher.InstructionOpcodeMap[opcode]
	if ok {
		format = ftmp
	}
	return format
}

func (fetcher InstructionFetcher) FetchWord(word uint32) (Instruction, error) {
	var opcode Opcode = Opcode(word & 0x7F) // first 6 bits only
	var format Format = GetFormatFromOp(opcode, fetcher)
	if format == FormatUnknown {
		; // generate error 
	}

	var instruction Instruction


	return instruction, nil
}


// ------------ helpers -----------------

func getFunct3(word uint32) uint8 {
	return uint8((word >> 12) & 0x07)
}

func getFunct7(word uint32) uint8 {
	return uint8((word >> 25) & 0x7F)
}

func getRd(word uint32) uint8 {
	return uint8((word >> 7) & 0x1F)
}

func getRs1(word uint32) uint8 {
	return uint8((word >> 15) & 0x1F)
}

func getRs2(word uint32) uint8 {
	return uint8((word >> 20) & 0x1F)
}

func getImm(word uint32, format Format) uint32 {
	var retval uint32 = 0

	switch format {
	case FormatR:
	case FormatI:
		var rawimm uint16 = uint16((word >> 20) & 0x0FFF)
		retval = (uint32((rawimm>>11)&1) * 0xFFFFF800) |
			uint32(((rawimm>>5)&0x3F)<<5) |
			uint32(((rawimm>>1)&0x0F)<<1) |
			uint32(rawimm&1)
	case FormatS:
		var immleft uint8 = uint8(word>>25) & 0x7F
		var immrigt uint8 = uint8(word>>7) & 0x1F
		retval = (uint32((immleft>>6)&1) * 0xFFFFF800) |
			(uint32(immleft&0x3F) << 5) |
			(uint32((immrigt>>1)&0x0F) << 1) |
			uint32(immrigt&1)
	case FormatB:
		var immleft uint8 = uint8(word>>25) & 0x7F
		var immrigt uint8 = uint8(word>>7) & 0x1F
		retval = (uint32((immleft>>6)&1) * 0xFFFFF000) |
			(uint32(immrigt&1) << 11) |
			(uint32(immleft&0x3F) << 5) |
			(uint32((immrigt>>1)&0x0F) << 1)
	case FormatU:
		retval = word & 0xFFFFF000
	case FormatJ:
		var rawimm uint32 = word >> 12
		retval = (((rawimm >> 19) & 1) * 0xFFF00000) |
			((rawimm & 0xFF) << 12) |
			(((rawimm >> 8) & 1) << 11) |
			(((rawimm >> 13) & 0x3F) << 5) |
			(((rawimm >> 9) & 0x0F) << 1)
	}

	return retval
}

