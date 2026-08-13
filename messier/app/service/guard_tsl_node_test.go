package service

import (
	"messier/app/model"
	"testing"
)

func TestAddNode(t *testing.T) {
	type args struct {
		data *model.TslNode
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			args: args{
				data: &model.TslNode{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := AddNode(tt.args.data); (err != nil) != tt.wantErr {
				t.Errorf("AddNode() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
