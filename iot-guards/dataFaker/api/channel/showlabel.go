package channel

import (
	"dataFaker/equipment"
	"dataFaker/equipment_db"
	"github.com/gogf/gf/v2/net/ghttp"
	"html/template"
)

/*// StructSliceToMapSlice : struct切片转为map切片
func StructSliceToMapSlice(source interface{}) []map[string]interface{}{
	// 判断，interface转为[]interface{}
	v := reflect.ValueOf(source)
	if v.Kind() != reflect.Slice {
		glog.Error("ERROR: Unknown type, slice expected.")
	}
	l := v.Len()
	ret := make([]interface{}, l)
	for i := 0; i < l; i++ {
		ret[i] = v.Index(i).Interface()
	}

	// 转换之后的结果变量
	res := make([]map[string]interface{}, 0)

	// 通过遍历，每次迭代将struct转为map
	for _, elem := range ret {
		data := make(map[string]interface{})
		objT := reflect.TypeOf(elem)
		objV := reflect.ValueOf(elem)
		for i := 0; i < objT.NumField(); i++ {
			data[objT.Field(i).Name] = objV.Field(i).Interface()
		}
		res = append(res, data)
	}
	return res
}*/

var total = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>物联网数据定义表</title>
</head>
<body>
<table border="1">
  <thead>
  <tr>
    <th rowspan="2">序号</th>
    <th rowspan="2">代号</th>
    <th rowspan="2">名称</th>
	<th rowspan="2">描述说明</th>
    <th colspan="2">Stt</th>
    <th colspan="2">Ctrl</th>
  </tr>
  <tr>
    <th>字段数量</th>
    <th>详情</th>
    <th>字段数量</th>
    <th>详情</th>
  </tr>
  </thead>
  <tbody>
  {{range $user := .}}
  <tr>
    <td>{{$user.ID}}</td>
    <td>{{$user.Code}}</td>
    <td>{{$user.Name}}</td>
	<td>{{$user.Description}}</td>
    <td>{{$user.FieldNumber}}</td>
    <td>
		{{range $key,$val := $user.Detail}}
		{{$key}}:{{$val}}<br/>
		{{end}}
	</td>
    <td>
{{if gt $user.CtrlFieldNumber 0}}
	{{$user.CtrlFieldNumber}}
{{else}}
-
{{end}}
</td>
    <td>
		{{range $key,$val := $user.CtrlDetail}}
		{{$key}}:{{$val}}<br/>
		{{end}}
	</td>
  </tr>
  {{end}}
  </tbody>
</table>
</body>
</html>`

type ChannelWriter struct {
	buf []byte
}

func (c ChannelWriter) Write(p []byte) (n int, err error) {
	c.buf = append(c.buf, p...)
	return 0, err
}
func (c ChannelWriter) String() string {
	return string(c.buf)
}

func ShowLabel(r *ghttp.Request) {
	// 解析指定文件生成模板对象
	t := template.New("index.html")
	tem, err := t.Parse(total)
	if err != nil {
		r.Response.Write("读取文件失败,err")
	}
	// 利用给定数据渲染模板，并将结果写入w
	res, err := equipment.GetLabel()

	tem.Execute(r.Response.Writer, res)
	r.Response.Write()
}
func ShowLabelNew(r *ghttp.Request) {
	// 解析指定文件生成模板对象
	t := template.New("index.html")
	tem, err := t.Parse(total)
	if err != nil {
		r.Response.Write("读取文件失败,err")
	}
	// 利用给定数据渲染模板，并将结果写入w
	res, err := equipment_db.GetLabel()

	tem.Execute(r.Response.Writer, res)
	r.Response.Write()
}

/*type ControllerTemplate struct {
	gmvc.Controller
}

func (c *ControllerTemplate) Info() {
	res,err := equipment.GetLabel()
	if err != nil {
		glog.Error("获取数据失败")
		return
	}
	for _, v := range StructSliceToMapSlice(res) {
		c.View.Assigns(v)
		c.View.Display("C:/Users/HXBR/iot-guards/dataFaker/api/faker/label.html")
	}

}
*/

/*func Labeltwo(r *ghttp.Request){
//tem,err := template.ParseFiles("C:/Users/HXBR/iot-guards/dataFaker/api/faker/label.html")
//if err != nil{
//	fmt.Println("读取文件失败,err",err)
//	return
//}
// 利用给定数据渲染模板，并将结果写入w
res,err := equipment.GetLabel()
if err != nil {
	glog.Info("获取数据失败")
	return
}
//StructSliceToMapSlice(res)
//err = tem.Execute(os.Stdout, res)
r.Response.WriteTplContent("C:/Users/HXBR/iot-guards/dataFaker/api/faker/label.html",g.Map{"data":StructSliceToMapSlice(res)})
/*parse, err := g.View().Parse(context.TODO(), `C:/Users/HXBR/iot-guards/dataFaker/api/faker/label.html`, res)
if err != nil {
	glog.Error(err)
	return
}*/

//r.Response.WriteTplContent(tem, res)
