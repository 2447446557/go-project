#fluxAgent
## 从flux实时数据库获取能耗小时数据，上报到平台

1. 通过list接口，获取要处理的channel；
2. 并发读取flux，计算小时能耗；
3. 通过submit接口，提交到平台

### 前提说明

* 能够访问到list、submit接口
* 能够读取flux数据库
* 项目channel配置正确
* 项目后端运行正常

### 使用方法

满足上述条件，在任意pc、服务器上均可执行（建议linux环境，需要大量并发）

#### 两种处理和调用方式

* 当日数据处理
```shell
./fluxAgent 
```
* 指定日期数据处理。根据api返回的、缺少的小时信息，逐一进行补齐
```shell
./fluxAgent yyyy-mm-dd fix
```

#### linux后台运行

```shell
nohup ./fluxAgent >> fluxAgent_yyyy-mm-dd.log &
```
* 没有自恢复、驻守运行逻辑，一旦异常崩溃后续无法处理


### 注意事项

* 大量并发请求、处理，建议非业务繁忙时段执行
* 可能存在请求过多、打开文件/端口过多等风险


### 配置项说明

#### 需要配置文件config.toml，可保存到二进制同级目录或同级config目录内

#### config.toml示例

```toml
# 日志等级（默认INFO，可用DEBUG、ERROR）
logLevel="INFO"

# 项目配置（支持多个项目）
# 项目ID
projects=[59,100,1001]

# 并发任务数量（建议不超过50）
taskNum = 30

# 任务处理间隔（建议不低于10，单位：ms）
taskInterval = 50

# 接口配置
[url]
# channel获取接口URL
list="http://10.254.253.249:9500/api/v1/getChannelInfoByProjectId?ignoreStatus=1"
#list="http://192.168.31.14:9500/api/v1/getChannelInfoByProjectId"

# 结果上报接口URL
submmit="http://10.254.253.249:9500/api/v1/submitEnergyInfoByChannelId"
#submmit="http://127.0.0.1:9500/api/v1/submitEnergyInfoByChannelId"

# 当日模式，循环计算间隔（建议不小于900，单位：s）
# 以900为例，差不多相当于每小时计算4次小时能耗
interval=900

# flux配置
[flux]
# 服务器ip:端口
host = "http://10.254.253.236:8086"
# 用户名（默认空）
user = ""
# 密码（默认空）
password = ""
# 数据库名称（必须，不可为空）
dbname = "testdb21"

# end
```

