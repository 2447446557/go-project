# API接口文档规范

基于 swagger（swag），通过格式化的注释实现。

接口文档浏览URL：http://ip:端口/apiDoc/

### 注释文应添加到每个restFull接口的具体实现函数前

注意与函数功能实现文档区分。

```
// @Summary 空调节能统计               		【接口名称】
// @Description 根据项目id获取项目空调节能		【接口功能说明，特别事项备注】【第1行】
// @Description 返回节能量、节能率        		【接口功能说明，特别事项备注】【第2行】
// @X-module  {"name": "module-name"}		【模块类别扩展，按统一按下面定义填写module-name】
// @Tags 首页大屏,TODO                       【标签，多个逗号分割；模块内归类用；导出excel的接口，必须添加“报表”tag】
// @Accept json                             【接收数据格式，固定内容】
// @Produce  json                        	【响应数据格式，通常为json；文件返回接口为：application/octet-stream】
// @Param prj_id path integer true "项目ID"	example(15) 	【参数，根据接口具体列举；具体格式为：】
// @Param name path string false "名称"	 	            【*参数名 参数类别 参数类型 是否必填 解释说明 example/default/min/max/enum标签】
// @Param token query string false "密钥" 	            【*参数类别：path、query、formData、header、body】
// @Param pass formData string true "密码" 	            【*参数类型：string (string)、integer (int, uint, uint32, uint64)、number (float32)、boolean (bool)、user defined struct】
// @Success 200 {object} response.CommonRes{data=define.AirEnengyFormat} "解释说明"
// @Router /api/v1/getAirEnergyCount/{prj_id} [get] 【路由；支持多个】
```

* TODO 表示本接口有待完成任务；完成后，通知添加人确认后移除


### 参数说明

#### 请求参数

* 枚举型数据，可在@Param行增加 Enums(1, 2, 3) 进行注释
* 在@Param行增加 default(A)注释，表示默认值为A【按openAPI规范仅适用于，非必填参数；通常情况使用，example注释默认值】
* **必须在@Param行增加 example(A)注释，给参数指定默认值为A（不区分类型）**

```
// @Param id path integer true "project id" example(1)
// @Param enumstring query string false "string enums" Enums(A, B, C) default(A)
// @Param enumint query integer false "int enums" Enums(1, 2, 3)
// @Param enumnumber query number false "int enums" Enums(1.1, 1.2, 1.3)
```

* 请求参数@Param对应结构体成员，必须写明中文名称、v字段（参数交验规则）

```
//验证码核对请求结构体
type Captcha struct {
	Captcha string `json:"captcha" v:"required|min-length:1"` // 验证码
	Value   int64  `json:"value" v:"required|min:0"`          // 验证码的值
}
```


#### 响应参数

* 必须使用 response.CommonRes{data=RESPONSE} 进行注释说明。RESPONSE替换为实际返回的数据类型，可以为基本类型、如string、int，也可以为结构体、如define.AirEnengyFormat。

```
// @Success 200 {object} response.CommonRes{data=define.AirEnengyFormat} "成功响应"
// @failure 400 {object} response.CommonRes{data=string} "失败响应，返回错误代码和信息"
// @Header 200 {string} Location "/entity/1"
```

* 响应参数对应结构体成员，必须写明中文名称、example字段
* 枚举型数据，中文名称内写明枚举值含义，并通过enums字段列举所有可用值

```
//项目能源响应结构体
type ProjectEnergyFormat struct {
	*ComprehensiveEnergyConsumptionFormat
	Status string  `json:"status" enums:"str1,str2" example:"str1"` // 状态，str1 内容说明、str2 内容说明
	Efv    float64 `json:"efv" example:"1"`                         // 能效值
}
```


详细语法说明参加：https://github.com/swaggo/swag


### module-name 清单及对应中文

根据开发进度，不定期更新

	"auth":              "账户管理"
	"hvac":              "中央空调"
	"disemas-vision":    "disemas区域平台-能源看板"
	"disemas-workbench": "disemas区域平台-工作台"
	"gems":              "能源监测"
	"index":             "sems用户平台-工作台首页"
	"notice":            "通知报警"
	"pdms":              "智能配电"
	"pocol":             "用电管控"
	"project":           "项目类"
	"user":              "用户类"
	"vision":            "sems用户平台-首页大屏"
	"intro":             "帮助说明"
	"ws":                "消息服务"
	
	
	
### 文档历史 

*  2021-09-02，初稿提交 by  代德虎