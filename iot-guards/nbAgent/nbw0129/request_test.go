package nbw0129

import (
	"testing"
)

func Test_GetMeterData(t *testing.T) {
	frame, err := GetMeterData("6833403477336058")
	if err != nil {
		t.Errorf("GetMeterData error:%s", err)
	}
	t.Logf("frame: %x\n", frame)
}
func Test_CloseMeterValve(t *testing.T) {
	frame, err := CloseMeterValve("6833403477336058")
	if err != nil {
		t.Errorf("CloseMeterValve error:%s", err)
	}
	t.Logf("frame: %x\n", frame)
}
