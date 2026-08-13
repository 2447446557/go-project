package service

import (
	"messier/app/define"
	"testing"
)

func TestAddCommInterface(t *testing.T) {
	localSerial := map[string]interface{}{"name": "111", "baudRate": "9600", "parity": "N", "dataBits": "8", "stopBits": "1", "timeout": "2", "interval": "1"}
	localTcpServer := map[string]interface{}{"iP": "10.253.253.151", "port": "2022", "timeout": "100", "interval": "11"}
	localTcpClient := map[string]interface{}{"ip": "10.253.253.151", "port": "2022", "timeout": "100", "interval": "11"}
	localIoIn := map[string]interface{}{"name": "local io in"}
	localIoOut := map[string]interface{}{"name": "local io out"}
	type args struct {
		data *define.AddCommInterface
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			args: args{
				data: &define.AddCommInterface{
					Name:  "LocalSerial",
					Type:  "LocalSerial",
					Param: localSerial,
				},
			},
		},
		{
			args: args{
				data: &define.AddCommInterface{
					Name:  "LocalTCPServer",
					Type:  "TcpClient",
					Param: localTcpServer,
				},
			},
		},
		{
			args: args{
				data: &define.AddCommInterface{
					Name:  "LocalTcpClient",
					Type:  "TcpClient",
					Param: localTcpClient,
				},
			},
		},
		{
			args: args{
				data: &define.AddCommInterface{
					Name:  "IoOut",
					Type:  "IoOut",
					Param: localIoOut,
				},
			},
		},
		{
			args: args{
				data: &define.AddCommInterface{
					Name:  "IoIn",
					Type:  "IoIn",
					Param: localIoIn,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := AddCommInterface(tt.args.data); (err != nil) != tt.wantErr {
				t.Errorf("AddCommInterface() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
