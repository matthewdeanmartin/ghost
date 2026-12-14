package sensor

import "testing"

func TestWingetInventory(t *testing.T) {
	p := parseWinget(`Name Id Version Available Source
---------------------
Example App 12 Example.App 1.0 2.0 winget
Another Tool Another.Tool 2.1 2.2
Uncertain Example.Unknown Unknown 3.2 winget
3 upgrades available.
1 package(s) have version numbers that cannot be determined.
`)
	if p.Count != 2 || p.Packages[0].ID != "Example.App" || p.Packages[0].Name != "Example App 12" || p.Packages[0].Source != "winget" || p.Packages[1].Source != "" || p.Packages[1].Installed != "2.1" {
		t.Fatal(p)
	}
}
