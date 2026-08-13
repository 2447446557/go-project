package fix

import (
	"github.com/gogf/gf/os/gtime"
	"testing"
)

// 2024-02-21 16:13:46
func Test_findDiff(t *testing.T) {
	type args struct {
		dbName    string
		tableName string
		start     *gtime.Time
		end       *gtime.Time
		ct        int
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				dbName:    "rwhsl_backup",
				tableName: "2520121040211011",
				start:     gtime.New("2024-02-01 16:13:46"),
				end:       gtime.Now(),
				ct:        10,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findDiff(tt.args.dbName, tt.args.tableName, tt.args.start, tt.args.end, tt.args.ct)
		})
	}
}

func Test_fixElectricTable(t *testing.T) {
	type args struct {
		dbName    string
		tableName string
		start     *gtime.Time
		end       *gtime.Time
		ct        int
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				dbName:    "rwhsl_backup",
				tableName: "2520121040211011",
				start:     gtime.New("2024-01-01 00:00:00"),
				end:       gtime.Now(),
				ct:        10,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fixElectricTable(tt.args.dbName, tt.args.tableName, tt.args.start, tt.args.end, tt.args.ct)
		})
	}
}

func Test_supplyNoData(t *testing.T) {
	type args struct {
		dbName    string
		tableName string
		start     *gtime.Time
		end       *gtime.Time
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				dbName:    "rwhsl_backup",
				tableName: "2520121040211012",
				start:     gtime.New("2024-01-12 17:43:00"),
				end:       gtime.New("2024-01-17 16:43:00"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			supplyNoData(tt.args.dbName, tt.args.tableName, tt.args.start, tt.args.end)
		})
	}
}
