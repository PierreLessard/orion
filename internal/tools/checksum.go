package tools

import (
	"encoding/hex"
	"fmt"
	"hash/adler32"
	"hash/crc32"
	"hash/crc64"
	"strings"
)

type crcParams struct {
	name          string
	width         uint
	poly, init    uint64
	refIn, refOut bool
	xorOut        uint64
}

var smallCRCs = []crcParams{
	{"CRC-8/SMBUS", 8, 0x07, 0, false, false, 0},
	{"CRC-8/MAXIM", 8, 0x31, 0, true, true, 0},
	{"CRC-16/ARC", 16, 0x8005, 0, true, true, 0},
	{"CRC-16/CCITT-FALSE", 16, 0x1021, 0xFFFF, false, false, 0},
	{"CRC-16/XMODEM", 16, 0x1021, 0, false, false, 0},
	{"CRC-16/KERMIT", 16, 0x1021, 0, true, true, 0},
	{"CRC-16/MODBUS", 16, 0x8005, 0xFFFF, true, true, 0},
}

func reflect(v uint64, w uint) uint64 {
	var r uint64
	for i := uint(0); i < w; i++ {
		if v&(1<<i) != 0 {
			r |= 1 << (w - 1 - i)
		}
	}
	return r
}

// CRC computes a CRC of width ≤ 64 bit by bit using Rocksoft parameters.
func CRC(p crcParams, data []byte) uint64 {
	mask := uint64(1)<<p.width - 1
	if p.width == 64 {
		mask = ^uint64(0)
	}
	top := uint64(1) << (p.width - 1)
	crc := p.init
	for _, b := range data {
		v := uint64(b)
		if p.refIn {
			v = reflect(v, 8)
		}
		crc ^= v << (p.width - 8)
		for i := 0; i < 8; i++ {
			if crc&top != 0 {
				crc = (crc << 1) ^ p.poly
			} else {
				crc <<= 1
			}
			crc &= mask
		}
	}
	if p.refOut {
		crc = reflect(crc, p.width)
	}
	return (crc ^ p.xorOut) & mask
}

// Luhn reports whether a digit string passes the Luhn check.
func Luhn(d string) bool {
	if len(d) < 2 {
		return false
	}
	return luhnSum(d)%10 == 0
}

func luhnSum(d string) int {
	sum := 0
	double := false
	for i := len(d) - 1; i >= 0; i-- {
		n := int(d[i] - '0')
		if double {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		double = !double
	}
	return sum
}

// LuhnCheckDigit returns the digit to append to d.
func LuhnCheckDigit(d string) int {
	return (10 - luhnSum(d+"0")%10) % 10
}

// Checksum: inputHex reads the input as hex bytes.
func Checksum(in string, inputHex bool) (Result, error) {
	if in == "" {
		return R(""), nil
	}
	data := []byte(in)
	if inputHex {
		h := strings.Join(strings.Fields(strings.ReplaceAll(in, "0x", "")), "")
		b, err := hex.DecodeString(h)
		if err != nil {
			return Result{}, fmt.Errorf("not valid hex: %v", err)
		}
		data = b
	}
	type row struct{ name, val string }
	var rows []row
	for _, p := range smallCRCs {
		rows = append(rows, row{p.name, fmt.Sprintf("%0*X", p.width/4, CRC(p, data))})
	}
	rows = append(rows,
		row{"CRC-32", fmt.Sprintf("%08X", crc32.ChecksumIEEE(data))},
		row{"CRC-32C", fmt.Sprintf("%08X", crc32.Checksum(data, crc32.MakeTable(crc32.Castagnoli)))},
		row{"CRC-32/BZIP2", fmt.Sprintf("%08X", CRC(crcParams{"", 32, 0x04C11DB7, 0xFFFFFFFF, false, false, 0xFFFFFFFF}, data))},
		row{"CRC-64/XZ", fmt.Sprintf("%016X", crc64.Checksum(data, crc64.MakeTable(crc64.ECMA)))},
		row{"Adler-32", fmt.Sprintf("%08X", adler32.Checksum(data))},
	)
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(dimLabel(r.name, 18) + r.val + "\n")
	}
	if d := digitsOnly(in); !inputHex && d != "" && len(strings.Join(strings.Fields(strings.ReplaceAll(in, "-", "")), "")) == len(d) {
		b.WriteString("\n")
		if Luhn(d) {
			b.WriteString(dimLabel("Luhn", 18) + okText("valid") + "\n")
		} else {
			b.WriteString(dimLabel("Luhn", 18) + errText("invalid") + "\n")
		}
		b.WriteString(dimLabel("Luhn check digit", 18) + fmt.Sprintf("%d  → %s%d", LuhnCheckDigit(d), d, LuhnCheckDigit(d)) + "\n")
	}
	return Result{Out: strings.TrimRight(b.String(), "\n"), Info: fmt.Sprintf("%d bytes", len(data))}, nil
}
