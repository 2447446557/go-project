package nbe0923

import (
	"testing"
	"time"
)

// func Test_GetMeterData(t *testing.T) {
// 	frame, err := GetMeterData("202011100001")
// 	if err != nil {
// 		t.Errorf("GetMeterData error:%s", err)
// 	}
// 	t.Logf("frame: %x\n", frame)
// }
// func Test_CloseMeterValve(t *testing.T) {
// 	frame, err := CloseMeterValve("202011100001")
// 	if err != nil {
// 		t.Errorf("CloseMeterValve error:%s", err)
// 	}
// 	t.Logf("frame: %x\n", frame)
// }

func Test_setMeterPower(t *testing.T) {
	ret, err := setMeterPower("992102280493", "on")
	t.Logf("frame: %X, error:%s\n", ret, err)
	ret, err = setMeterPower("992102280493", "off")
	t.Logf("frame: %X, error:%s\n", ret, err)
}

func Test_getMeterEp(t *testing.T) {
	ret, err := getMeterEp("882006060216")
	t.Logf("frame: %X, error:%s\n", ret, err)

}
func Test_getMeterEps(t *testing.T) {
	ret, err := getMeterEps("882006060216")
	t.Logf("frame: %X, error:%s\n", ret, err)
}

func Test_getMeterEpa(t *testing.T) {
	ret, err := getMeterEpa("882006060216")
	t.Logf("frame: %X, error:%s\n", ret, err)

}
func Test_setDateTime(t *testing.T) {
	now := time.Now()
	ret, err := setDateTime("202011100001", now, nil, nil)
	t.Logf("%s,frame: %X, error:%s\n", now.Format("2006-01-02 15:04:05"), ret, err)
}

func Test_setDateTime2(t *testing.T) {
	now, err := time.Parse("2006-01-02 15:04:05", "2021-07-22 16:39:33")
	ret, err := setDateTime("882103130053", now, nil, nil)
	t.Logf("%s,frame: %X, error:%s\n", now.Format("2006-01-02 15:04:05"), ret, err)
}

func Test_setHeartbeat(t *testing.T) {
	//ret, err := setHeartbeat("202011100001", 1, nil)
	ret, err := setHeartbeat("992102280740", 10, nil)
	t.Logf("frame: %X, error:%s\n", ret, err)

	ret, err = setHeartbeat("882006060216", 5, nil)
	t.Logf("frame: %X, error:%s\n", ret, err)
}

func Test_setIpAndPort(t *testing.T) {
	ret, err := setIpAndPort("882004241136", "39.101.211.113,8511", nil)
	t.Logf("frame: %X, error:%s\n", ret, err)

	ret, err = setIpAndPort("202011100001", "43.226.152.181,7000", nil)
	t.Logf("frame: %X, error:%s\n", ret, err)
}

func Test_getDayFreeze(t *testing.T) {
	i := 1
	for {

		ret, err := getDayFreeze("202011100001", uint8(i))
		t.Logf("%d, frame: %X, error:%s\n", i, ret, err)
		i++
		if i > 31 {
			return
		}
	}

}

func Test_getThreeMeterQ(t *testing.T) {
	ret, err := getThreeMeterQ("882004241136")
	t.Logf("frame: %X, error:%s\n", ret, err)
}
