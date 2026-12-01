package writeattribution

import (
	"testing"
	"time"
)

func TestVirtBlockCounters(t *testing.T) {
	input := "Domain: 'iStoreOS'\n  block.0.name=vda\n  block.0.path=/volume/router.qcow2\n  block.0.wr.bytes=0\n  block.1.name=cdrom\n\nDomain: 'second'\n  block.0.name=sda\n  block.0.wr.bytes=24576\n"
	got := parseVirtBlocks(input)
	if len(got) != 2 || got[0].name != "iStoreOS" || got[0].path != "/volume/router.qcow2" || got[1].written != 24576 {
		t.Fatalf("unexpected block statistics: %+v", got)
	}
	if vmGuest([]string{"qemu-system-x86_64","-name","guest=iStoreOS,debug-threads=on"}) != "iStoreOS" {
		t.Fatal("libvirt guest name not recognized")
	}
}

func TestVMIntervals(t *testing.T) {
	start := time.Unix(100,0)
	var v vmMeter
	add := func(min int, sectors, bytes uint64) {
		v.record(start.Add(time.Duration(min)*time.Minute),"disk",sectors,map[string]vmCounter{
			"identity": {VMDisk{Name:"router",Source:"disk",OnSSD:true},bytes},
		},"")
	}
	add(0,100,1000)
	if len(v.snapshot(start)) != 0 { t.Fatal("first sample must only set baseline") }
	add(1,120,2500)
	add(2,135,2500)
	add(7,200,9000)
	add(8,210,5)
	rows := v.snapshot(start.Add(8*time.Minute))
	if len(rows)!=1 || rows[0].Bytes!=1500 || rows[0].SSDBytes!=35*512 || rows[0].Seconds!=120 || rows[0].LastBytes!=0 {
		t.Fatalf("invalid window or counter reset: %+v",rows)
	}
	if len(v.snapshot(start.Add(25*time.Hour)))!=0 { t.Fatal("expired sample retained") }
}
