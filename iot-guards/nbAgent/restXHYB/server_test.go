package restXHYB

import (
	"nbiot-guard/libs"
	"testing"

	"github.com/gogf/gf/frame/g"
)

func TestGetPlatformInstruction(t *testing.T) {
	tests := []struct {
		name    string
		want    []*libs.ResponseData
		wantErr bool
	}{
		{},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetPlatformInstruction()
			if (err != nil) != tt.wantErr {
				t.Errorf("GetPlatformInstruction() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			g.Dump(got)
		})
	}
}
