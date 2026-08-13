# clearFluxAgent
## flux脏数据清洗工具
1. 根据项目ID获取channel
2. 根据channel和日期获取channel的数据
3. 修复当天的数据
    1. 获取当前channel数据
    2. 获取空白时间段
    3. 如果存在空白时间段
       1. 删除空白时间段
       2. 对零点位置补充数据
4. 修复前一天+当天的数据「处理零点为0的情况」
5. 修复当天+后一天的数据「处理23点为0的情况」
### 前提说明
1. 需要获取到channel，网络要通讯
2. influx能够正常访问

### 使用方法
1. 直接编译运行 - 默认修复当天的数据
```shell
./clearFluxAgent
```
2. 带参数运行 - 修复某一天的数据
```shell
./clearFluxAgent 2022-03-01 
```

### 注意事项
无

### 配置项说明
```toml
# 日志等级
log="DEBUG"

# 项目ID
projects=[59]

# 请求channel的路由
[url]
list="http://10.254.253.249:9500/api/v1/getChannelInfoByProjectId?ignoreStatus=0"
#list="http://192.168.31.14:9500/api/v1/getChannelInfoByProjectId"

# influx配置
[flux]
host = "http://10.254.253.236:8086" # ip:port
user = "" # 用户名
password = "" # 密码
dbname = "testdb21" # 数据库名
interval=50 # 执行时间间隔

```