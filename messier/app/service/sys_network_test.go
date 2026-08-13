package service

import (
	"messier/app/define"
	"reflect"
	"testing"

	"github.com/gogf/gf/frame/g"
)

func Test_sysNetwork_GetHostInfo(t *testing.T) {
	tests := []struct {
		name    string
		want    *define.SysInfo
		wantErr bool
	}{
		{
			name: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &sysNetwork{}
			got, err := s.GetHostInfo()
			if (err != nil) != tt.wantErr {
				t.Errorf("GetHostInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetHostInfo() got = %v, want %v", got, tt.want)
			}
			g.Dump(got)
		})
	}
}
