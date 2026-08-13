package format

import (
	"crypto/md5"
	"fmt"
)

func GetMd5(p string) string {
	b := []byte(p)                           //转数组 为b
	v := fmt.Sprintf("%x", md5.Sum(b))[2:10] //加密
	return v
}
