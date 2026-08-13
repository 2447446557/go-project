# mqSttAgent5
## mqtt实时消息处理

订阅mqtt主题，以共享方式处理数据。实现以下功能：
* 解析处理消息，文本格式、uricp协议
* 保存到influxdb，支持双写
* 转发到nsq
* 提供基于redis的实时数据缓存及统计

### 前提说明

* 基于mqtt v5.0 共享订阅（shared topic）
* 要注意客户端性能与消息接收速率，否则会引发消息堆积、消息丢弃、客户端崩溃等错误。

### 使用方法

0、go build后，复制二进制文件mqSttAgent5、config.toml到安装目录。注意：mqSttAgent5要有可执行权限
```shell
chmod +x mqSttAgent5
```

1、根据实际的mqtt、influx等服务的安装部署情况，修改配置文件内容

关键修改内容：
```shell
[mqtt]
broker = "实际的mqbroker服务器地址和端口"
clientId = "客户端id前缀，在服务器全局保证唯一"
dataTopic = "要处理主题，以共享（组）模式订阅"
clientCount = 3 #处理协程数量，mq实际客户端Id为：clientId_1、clientId_2、clientId_3

[flux]
host = "influxdb数据库地址，http://host:port"
user = "访问用户名，依据实际填写，未设置空；【用户要有写入权限】"
password = "访问密码，依据实际填写，未设置空"
dbname = "数据库名称，依据实际填写"

# 后备influxdb配置，同上

```
其他配置详见config.toml内容。

2、直接运行
```shell
./mqSttAgent5
```

3、后台运行，nohup启动方式
```shell
nohup ./mqSttAgent5 > mqSttAgent5.log &
```
终端窗口关闭，依然可以运行。但是异常、重启动之后，不会再运行

4、注册为系统服务，systemd守护【推荐】

新建systemd服务配置.service文件，注册后即可通过systemctl管理。主要步骤如下：

```shell
#新建文件 mqSttAgent5.service
vim /usr/lib/systemd/system/mqSttAgent5.service

#写入以下内容
#注意 /home/zhtk/ZHTK/mqSttAgent5/mqSttAgent5 要改为自己实际的文件路径
#文件名称为 mqSttAgent5 则表示我们新建的服务名称为 mqSttAgent5
[Unit]
Description=mqSttAgent5
After=syslog.target network.target

[Service]
Type=simple
ExecStart=/home/zhtk/ZHTK/mqSttAgent5/mqSttAgent5

[Install]
WantedBy=multi-user.target

```shell
#启动
systemctl daemon-reload
systemctl start svnadmind

#查看状态
systemctl status svnadmind

#加入开机自启动
systemctl enable svnadmind

#取消开机自启动
systemctl diable svnadmind
```

多开的话，建立多个不同名称的service文件、指向不同路径下的mqSttAgent5可执行文件即可（不能指向同一文件）。
建议通过增加【协程数，修改mqtt.clientCount】来增加处理能力。

5、redis存储key说明：
* ZHTK:redbInitTime：list类型，value为以时间字符串格式保存的程序启动时刻；最近一次在前
* ZHTK:latestValue：hash类型，filed为channel；value为最新实时数据，unixNanoTimeStamp:f1,val1;f2,val2;f3,val3
* ZHTK:totalCount: hash类型，field为channel；value为该channel数据上报的次数

### 注意事项

* 【生产环境】logLevel必须大于DEBU级别，否则会产生大量日志、占用系统资源
* 多开时，无论是否在同一主机上、都需要保证mqtt.clientId不同
* 需要注意消费能力，存在消息丢弃的可能

### 配置项说明

《详见config.toml内说明》


# 新增需求 2025年12月15日
适配租户业务，实现多项目ID接收，分别落盘不同的数据库以及redis
1. 数据接收后，根据mqtt的topic 获取项目ID；数据到队列时，存储设备对应的项目ID
2. 数据落盘时，根据项目ID转发到对应的influxdb1和influxdb3数据库，如果项目ID未配置，到默认的时序数据库中。
3. centrifugo消息根据数据的实际项目ID发送调整
4. redis数据，配置文件增加选项，是否增加项目ID
   - 如果开启选项,redis的key为 data:projectID:real:channelId
   - 如果关闭选项,redis 的key 为 data:real:channelId