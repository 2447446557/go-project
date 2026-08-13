package service

import (
	"context"
	"messier/app/define"
	"messier/app/util/report"
	"messier/app/util/report/mqttV5"
	"reflect"
	"testing"

	"github.com/gogf/gf/os/glog"
)

func TestGetDeviceNodeByReportId(t *testing.T) {
	type args struct {
		data *define.ReportId
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				data: &define.ReportId{1},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := GetDeviceNodeByReportId(tt.args.data)
			if err != nil {
				return
			}
			glog.Info(id)
		})
	}
}

func TestReportBindDeviceNode(t *testing.T) {
	type args struct {
		data *define.ReportBindDeviceNodeRes
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			args: args{
				data: &define.ReportBindDeviceNodeRes{
					ReportId: 1,
					NodeList: []uint{32},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ReportBindDeviceNode(tt.args.data); (err != nil) != tt.wantErr {
				t.Errorf("ReportBindDeviceNode() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetReportNodeList(t *testing.T) {
	report.Init(context.TODO())
	type args struct {
		data *define.GetReportNodeListReq
	}
	tests := []struct {
		name    string
		args    args
		want    []*mqttV5.ReportServiceGW
		wantErr bool
	}{
		{
			args: args{
				data: &define.GetReportNodeListReq{
					ReportId: define.ReportId{Id: 1},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetReportNodeList(tt.args.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetReportNodeList() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetReportNodeList() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetReportNodeStatus(t *testing.T) {
	type args struct {
		data *define.ReportId
	}
	tests := []struct {
		name    string
		args    args
		want    *define.GetReportNodeStatusRes
		wantErr bool
	}{
		{
			args: args{
				data: &define.ReportId{Id: 1},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetReportNodeStatus(tt.args.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetReportNodeStatus() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetReportNodeStatus() got = %v, want %v", got, tt.want)
			}
		})
	}
}
