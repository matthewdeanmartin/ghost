package sensor

import (
	"reflect"
	"strings"
	"testing"
)

func TestDriveHealthFromBothSystems(t *testing.T) {
	none := func(string) (NVMeHealth, bool) { return NVMeHealth{}, false }
	win, err := windowsDrives(`{"FriendlyName":"Fictional NVMe","HealthStatus":"Healthy"}`, none)
	if err != nil || len(win) != 1 || win[0].Assessment != "Healthy" {
		t.Fatal(win, err)
	}
	if sev, _ := (SmartPayload{Drives: win}).Classify(); sev != "info" {
		t.Fatal(sev)
	}
	win, err = windowsDrives(`[{"FriendlyName":"A","HealthStatus":"Unhealthy"},{"FriendlyName":"B","HealthStatus":"Warning"}]`, none)
	if sev, _ := (SmartPayload{Drives: win}).Classify(); err != nil || sev != "critical" {
		t.Fatal(sev, err)
	}
	if sev, _ := (SmartPayload{Drives: win[1:]}).Classify(); sev != "warning" {
		t.Fatal(sev)
	}
	// Property names are those of udisks 2.10. The drives are invented.
	const dump = `/org/freedesktop/UDisks2/block_devices/sda:
  org.freedesktop.UDisks2.Block:
    Drive:                      '/org/freedesktop/UDisks2/drives/Good'

/org/freedesktop/UDisks2/drives/Good:
  org.freedesktop.UDisks2.Drive:
    Model:                      Good Disk
  org.freedesktop.UDisks2.Drive.Ata:
    SmartFailing:               false
    SmartUpdated:               1797912380

/org/freedesktop/UDisks2/drives/Bad:
  org.freedesktop.UDisks2.Drive:
    Model:                      Bad Disk
  org.freedesktop.UDisks2.Drive.Ata:
    SmartFailing:               true
    SmartUpdated:               1797912380

/org/freedesktop/UDisks2/drives/Hot:
  org.freedesktop.UDisks2.Drive:
    Model:                      Hot NVMe
  org.freedesktop.UDisks2.NVMe.Controller:
    SmartCriticalWarning:       temperature
    SmartUpdated:               1797912380

/org/freedesktop/UDisks2/drives/Unread:
  org.freedesktop.UDisks2.Drive:
    Model:                      Unread Disk
  org.freedesktop.UDisks2.Drive.Ata:
    SmartFailing:               false
    SmartUpdated:               0

/org/freedesktop/UDisks2/drives/Card:
  org.freedesktop.UDisks2.Drive:
    Model:                      
`
	var got []string
	for _, d := range udisksDrives(dump) {
		sev, _ := (SmartPayload{Drives: []SmartDrive{d}}).Classify()
		got = append(got, d.Model+" "+sev+" "+d.Assessment)
	}
	want := []string{"Good Disk info SMART passed", "Bad Disk critical SMART predicts a failure", "Hot NVMe warning SMART critical warning: temperature",
		"Unread Disk info " + noVerdict, "unnamed drive info " + noVerdict} // never read is not healthy
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestBatteryHealthNeedsBothFigures(t *testing.T) {
	for _, tc := range []struct {
		full, design float64
		want         int
	}{{75590, 80000, 94}, {75590, 0, 0}, {0, 80000, 0}, {75590, 8000, 0}} {
		if p := batteryHealth(tc.full, tc.design, 3); p.HealthPct != tc.want || !p.HasBattery {
			t.Error(tc, p)
		}
	}
}

func TestPortsSayWhoCanReachThem(t *testing.T) {
	got := listening(socketTable(`LISTEN 0 4096 127.0.0.1:8787 0.0.0.0:* users:(("ghost",pid=4,fd=1))
LISTEN 0 128 0.0.0.0:22 0.0.0.0:*
LISTEN 0 128 [::]:22 [::]:*
LISTEN 0 128 127.0.0.53%lo:53 0.0.0.0:*
LISTEN 0 128 *:9090 *:*
LISTEN 0 128 [::1]:631 [::]:*
LISTEN 0 128 0.0.0.0:50000 0.0.0.0:*`))
	want := []ServiceInfo{
		{"a program of another account", "program", svcRunning, []string{"22 network", "53 this computer only", "631 this computer only", "9090 network"}},
		{"ghost", "program", svcRunning, []string{"8787 this computer only"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	if p := portsOf(dockerPorts("127.0.0.1:2283->2283/tcp, 6379/tcp, 0.0.0.0:80-81->80-81/tcp, [::]:80->80/tcp")); strings.Join(p, ",") != "80 network,81 network,2283 this computer only" {
		t.Fatal(p)
	}
}

func TestServicesRunningBrokenAndOnlyInstalled(t *testing.T) {
	list, idle, err := systemdServices("service", `[{"unit":"web.service","active":"active","sub":"running"},{"unit":"once.service","active":"active","sub":"exited"},
 {"unit":"db.service","active":"failed","sub":"failed"},{"unit":"off.service","active":"inactive","sub":"dead"},{"unit":"systemd-logind.service","active":"active","sub":"running"}]`,
		`[{"unit_file":"web.service","state":"enabled"},{"unit_file":"once.service","state":"enabled"},{"unit_file":"off.service","state":"enabled"},{"unit_file":"getty@.service","state":"enabled"},{"unit_file":"spare.service","state":"disabled"},{"unit_file":"x.service","state":"static"}]`)
	want := []ServiceInfo{{Name: "web", Kind: "service", State: svcRunning}, {Name: "db", Kind: "service", State: svcFailed}, {Name: "off", Kind: "service", State: svcWaiting}}
	if err != nil || idle != 1 || !reflect.DeepEqual(list, want) {
		t.Fatalf("%+v %d %v", list, idle, err)
	}
	p, err := windowsServices(`{"services":[{"DisplayName":"VPN","State":"Running","StartMode":"Auto"},{"DisplayName":"Updater","State":"Stopped","StartMode":"Auto"},{"DisplayName":"Old","State":"Stopped","StartMode":"Disabled"}],"ports":[{"Name":"vpn","Addr":"::","Port":51}]}`)
	if err != nil || p.Idle != 1 || len(p.Services) != 3 || p.Services[2].State != svcWaiting {
		t.Fatalf("%+v %v", p, err)
	}
}
