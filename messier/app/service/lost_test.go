package service

import (
	"context"
	_ "github.com/go-sql-driver/mysql"
	"messier/app/define"
	"messier/app/util/report"
	"testing"
)

func Test_Send(t *testing.T) {
	report.Init(context.Background())
	req := &define.DealReq{}
	req.Ids = []int{100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110}
	err := Lost.SendLostData(req)
	if err != nil {
		t.Error(err)
	}
}

func Test_Del(t *testing.T) {
	req := &define.DealReq{}
	req.Ids = []int{100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110}
	err := Lost.DelLostData(req)
	if err != nil {
		t.Error(err)
	}
}
