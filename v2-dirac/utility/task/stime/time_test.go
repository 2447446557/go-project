package stime

import "testing"

func TestTimingTask(t *testing.T) {
	type args struct {
		second string
		minute string
		hour   string
		day    string
		month  string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			args: args{
				second: "0",
				minute: "1",
				hour:   "2",
				day:    "*",
				month:  "*",
			},
			want: "0 1 2 * * 0,1,2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TimingTask(tt.args.second, tt.args.minute, tt.args.hour, tt.args.day, tt.args.month, "1,2,3")
			t.Log("CronTime: ", got)
			if got != tt.want {
				t.Errorf("TimingTask() = %v, want %v", got, tt.want)
			}
		})
	}
}
