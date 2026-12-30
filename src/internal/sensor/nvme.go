package sensor

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

// NVMeHealth is the drive's own SMART / Health Information log (NVMe log page 2).
// The way to read it without an administrator comes from computer_mummy, a
// sibling project, and so do the checks on what comes back.
type NVMeHealth struct {
	CriticalWarning byte   `json:"critical_warning"`
	EndurancePct    int    `json:"endurance_used_pct"` // can pass 100
	SparePct        int    `json:"spare_pct"`
	SpareFloorPct   int    `json:"spare_floor_pct"`
	PowerOnHours    uint64 `json:"power_on_hours"`
	MediaErrors     uint64 `json:"media_errors"`
}

const (
	nvmeLogSize  = 512
	nvmeProtocol = 40               // STORAGE_PROTOCOL_SPECIFIC_DATA
	nvmeHeader   = 8 + nvmeProtocol // STORAGE_PROTOCOL_DATA_DESCRIPTOR
)

// nvmeRequest is a STORAGE_PROPERTY_QUERY for log page 2.
func nvmeRequest() []byte {
	b := make([]byte, nvmeHeader+nvmeLogSize)
	// property 50 (device protocol specific), standard query, protocol NVMe,
	// data type log page, page 2, offset, where the data goes, its length
	for i, v := range []uint32{50, 0, 3, 2, 2, 0, nvmeProtocol, nvmeLogSize} {
		binary.LittleEndian.PutUint32(b[4*i:], v)
	}
	return b
}

// parseNVMe refuses an answer it does not recognise. Zeros would read as a drive
// with no wear and no errors.
func parseNVMe(b []byte) (NVMeHealth, bool) {
	var h NVMeHealth
	if len(b) < nvmeHeader {
		return h, false
	}
	word := func(i int) uint32 { return binary.LittleEndian.Uint32(b[4*i:]) }
	from := 8 + int64(word(6)) // counted from the protocol data, not the start
	if word(0) != nvmeHeader || word(1) != nvmeHeader || word(2) != 3 || word(3) != 2 || word(4) != 2 ||
		word(7) < nvmeLogSize || word(6) < nvmeProtocol || from+nvmeLogSize > int64(len(b)) {
		return h, false
	}
	log := b[from : from+nvmeLogSize]
	if strings.Trim(string(log), "\x00") == "" || log[3] > 100 || log[4] > 100 {
		return h, false
	}
	counter := func(at int) uint64 { // 128 bits, and nothing real needs the upper half
		if binary.LittleEndian.Uint64(log[at+8:]) != 0 {
			return math.MaxInt64
		}
		return min(binary.LittleEndian.Uint64(log[at:]), math.MaxInt64)
	}
	return NVMeHealth{CriticalWarning: log[0], SparePct: int(log[3]), SpareFloorPct: int(log[4]), EndurancePct: int(log[5]),
		PowerOnHours: counter(128), MediaErrors: counter(160)}, true
}

// say is worded for SmartPayload.Classify, which looks for "failing" and "warning".
func (h NVMeHealth) say() string {
	var bad []string
	level := "warning"
	for bit, what := range []string{"spare capacity is low", "temperature out of range", "reliability degraded by errors", "now read-only", "memory backup lost"} {
		if h.CriticalWarning&(1<<bit) != 0 {
			bad = append(bad, what)
			if bit == 2 || bit == 3 {
				level = "failing"
			}
		}
	}
	if h.CriticalWarning>>5 != 0 {
		bad = append(bad, fmt.Sprintf("code %#02x", h.CriticalWarning))
	}
	if h.EndurancePct >= 100 {
		bad = append(bad, "past its rated write endurance")
	}
	s := fmt.Sprintf("%d%% of write endurance used, %d%% spare (floor %d%%), %d media errors, %d hours on",
		h.EndurancePct, h.SparePct, h.SpareFloorPct, h.MediaErrors, h.PowerOnHours)
	if len(bad) > 0 {
		s = "SMART " + level + ": " + strings.Join(bad, ", ") + ". " + s
	}
	return s
}
