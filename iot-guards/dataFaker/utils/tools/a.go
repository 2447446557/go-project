package tools

import (
	"encoding/json"
	"fmt"
	log "github.com/gogf/gf/os/glog"
	"os"
	"strings"
)

type S struct {
	A     int    `json:"#"`
	Field string `json:"代号"`
	Types string `json:"FIELD6"`
	Name  string `json:"FIELD7"`
}

func A(tr, a string) {
	// 1 获取数据
	c := []*S{}
	json.Unmarshal([]byte(a), &c)
	log.Info(c)
	// 2 创建Stt 结构体
	fields := []string{}
	stts := []string{}
	retMaps := []string{}
	retInterfaces := []string{}
	rands := []string{}

	for _, s := range c {
		if len(Capitalize(s.Field)) == 0 {
			continue
		}
		fields = append(fields, strings.ToLower(s.Field))

		t := strings.ToLower(s.Types)
		switch t {
		case "uint", "udint":
			t = "int"
		case "float":
			t = "float32"
		default:
			t = "float32"
		}
		stts = append(stts, fmt.Sprintf("\t%v %v `json:\"%v\" value:\"%v\"` // %v",
			Capitalize(s.Field), t, strings.ToLower(s.Field), s.Name, s.Name))
		retMaps = append(retMaps,
			fmt.Sprintf(`"%v": s.%v,`, strings.ToLower(s.Field), Capitalize(s.Field)),
		)
		retInterfaces = append(retInterfaces, fmt.Sprintf("s.%v,", Capitalize(s.Field)))
		r := ""
		switch t {
		case "int":
			r = fmt.Sprintf("s.%v = rand.Intn(2)  //TODO：应该枚举范围内，随机选择一个", Capitalize(s.Field))
		case "float32":
			r = fmt.Sprintf("s.%v = tools.GetRandFloat32(10,20) // TODO: 需要根据实际情况调整上下限", Capitalize(s.Field))
		}

		rands = append(rands, r)
	}

	stt := getStt(stts)

	newChannel := getNewChannel()
	field :=
		`
func (s *Stt) Fields() []string {
	return []string{
	"time","` + strings.Join(fields, `","`) + `"}
}
`
	retMap := `
func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time":now,
		` + strings.Join(retMaps, "\n") + `
	}
}
`
	retInterface :=
		`
func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		` + strings.Join(retInterfaces, "\n") + `
	}
}
`
	rand :=
		`
func (s *Stt) simulate(on int,now time.Time) {
//TODO: 模拟数据
}
	func (s *Stt) rand(now time.Time) {
` + strings.Join(rands, "\n") + `
	}
`

	e :=
		`
//OneShot 返回map型模拟数据
func (s *Stt) OneShot(on int, now time.Time) map[string]interface{} {
	s.simulate(on,now)
	return s.retMap(now)
}

//OneFake 返回数组型假数据
func (s *Stt) OneFake(on int, now time.Time) []interface{} {
	//随机假数据
	s.rand(now)
	return s.retInterface(now)
}
`

	head :=
		`
package ` + tr + `
import (
	"dataFaker/utils/tools"
	"math/rand"
	"time"
)
`
	output := fmt.Sprint(head + "\n")
	output = output + fmt.Sprint(stt+"\n")
	output = output + fmt.Sprint(newChannel+"\n")
	output = output + fmt.Sprint(
		`func (s *Stt) Channel() string {
	return s.channel
}`+"\n")
	output = output + fmt.Sprint(field+"\n")
	output = output + fmt.Sprint(retMap+"\n")
	output = output + fmt.Sprint(retInterface+"\n")
	output = output + fmt.Sprint(rand+"\n")
	output = output + fmt.Sprint(e+"\n")
	createFileWithDir("output/"+tr+"/", "define.go", output)
}

// create file with dir if dir is not exist
// path is dir
// name is file name
func createFileWithDir(path string, name string, content string) {
	os.MkdirAll(path, os.ModePerm)
	file, _ := os.OpenFile(path+"/"+name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	defer file.Close()
	file.WriteString(content)
}

func getStt(stts []string) string {
	stt :=
		`
type Stt struct {
	channel string
`
	stt += strings.Join(stts, "\n")
	stt +=
		`
	l *tools.Linear
}
`
	return stt
}

func getNewChannel() string {
	return `
func NewChannel(channel string, sv int, max, sa float64, t time.Time) *Stt {

	stt := &Stt{
		channel: channel,
		l: tools.NewLinearGen(
			time.Date(2022, 3, 29, 0, 0, 0, 0, time.Local),
			time.Date(2023, 3, 29, 0, 0, 0, 0, time.Local),
			0,
			max+sa),
	}
	return stt
}
`
}

func Capitalize(str string) string {
	var upperStr string
	vv := []rune(str) // 后文有介绍
	for i := 0; i < len(vv); i++ {
		if i == 0 {
			if vv[i] >= 97 && vv[i] <= 122 { // 后文有介绍
				vv[i] -= 32 // string的码表相差32位
				upperStr += string(vv[i])
			} else {
				fmt.Println("Not begins with lowercase letter:" + str)
				return ""
			}
		} else {
			upperStr += string(vv[i])
		}
	}
	return upperStr
}
