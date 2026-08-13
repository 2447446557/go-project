package parse

import "testing"

func Test_getIntData(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			args: args{
				s: "da3733",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getIntData(tt.args.s); got != tt.want {
				t.Errorf("getIntData() = %v, want %v", got, tt.want)
			}
		})
	}
}
