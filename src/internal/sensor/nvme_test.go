package sensor

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestNVMeHealthLog(t *testing.T) {
	answer := func() []byte {
		b := make([]byte, nvmeHeader+nvmeLogSize)
		for i, v := range []uint32{48, 48, 3, 2, 2, 0, 40, 512} {
			binary.LittleEndian.PutUint32(b[4*i:], v)
		}
		return b
	}
	b := answer()
	if _, ok := parseNVMe(b); ok {
		t.Fatal("an empty log passed for a perfect drive")
	}
	b[48+3], b[48+4], b[48+5] = 100, 10, 5
	binary.LittleEndian.PutUint64(b[48+128:], 20288)
	h, ok := parseNVMe(b)
	if !ok || h.EndurancePct != 5 || h.PowerOnHours != 20288 || h.MediaErrors != 0 {
		t.Fatal(h, ok)
	}
	for _, cut := range [][]byte{nil, b[:40], b[:len(b)-1]} {
		if _, ok := parseNVMe(cut); ok {
			t.Fatal("read a log that was cut short")
		}
	}
	far := append([]byte{}, b...)
	binary.LittleEndian.PutUint32(far[24:], 0xffffffff)
	if _, ok := parseNVMe(far); ok {
		t.Fatal("read past the end")
	}
	for _, tc := range []struct {
		warning, used byte
		want          string
	}{{0, 5, "info"}, {0, 100, "warning"}, {1, 5, "warning"}, {2, 5, "warning"}, {4, 5, "critical"}, {8, 5, "critical"}, {64, 5, "warning"}} {
		b[48], b[48+5] = tc.warning, tc.used
		h, _ := parseNVMe(b)
		if sev, _ := (SmartPayload{Drives: []SmartDrive{{Assessment: h.say()}}}).Classify(); sev != tc.want {
			t.Error(tc, sev, h.say())
		}
	}
	list, err := windowsDrives(`{"DeviceId":"0","FriendlyName":"Fictional","HealthStatus":"Healthy"}`, func(id string) (NVMeHealth, bool) { return h, id == "0" })
	if err != nil || !strings.HasPrefix(list[0].Assessment, "Healthy. 5% of write endurance used") || list[0].NVMe == nil {
		t.Fatal(list, err)
	}
}
