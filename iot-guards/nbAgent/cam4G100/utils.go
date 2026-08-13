package cam4G100

import (
	"encoding/base64"

	"github.com/gogf/gf/os/gfile"
)

func ImageToFile(base64Str string, filePath string) {
	buf, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		return
	}
	gfile.PutBytes(filePath, buf)

}
