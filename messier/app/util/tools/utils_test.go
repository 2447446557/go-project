package tools

import "testing"

func TestEncryptPassword(t *testing.T) {
	type args struct {
		password string
		salt     string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			args: args{
				password: "sdBQ2022",
				salt:     "qwe",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EncryptPassword(tt.args.password, tt.args.salt); got != tt.want {
				t.Errorf("EncryptPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}
