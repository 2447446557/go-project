# guards

柏清能源 IoT 设备数据采集与处理**统一服务**（由 `iot-guards` 各 agent 合并重构而来）。

> 背景：原 iot-guards 仓库中 13 个独立 agent 各自为政（9 个 go.mod、3 个无 go.mod 的 GOPATH 项目、大量逐行复制的代码：uircp 协议 3+ 变体、InfluxDB 客户端 4 份、autopaho 连接 2 份、BCD 电表解析 2 份）。重构原则：**同一个端（机房）的服务合并为一个二进制**，用子命令区分；共享代码收敛为 `internal/pkg`；依赖重新选型（gf v1/v2 混用 → 标准生态）；保持线上配置格式兼容（旧 config.toml / config.yaml 直接可用）。

## 子命令

| 子命令 | 原服务 | 职责 | 配置 |
|---|---|---|---|
| `guards mqstt5` | mqSttAgent5 | 实时入库核心：MQTT v5 共享订阅 → InfluxDB 1.x/3.x 双写 + Redis 最新值/状态 + 失败留存 MySQL data_lost | config.toml |
| `guards datarecovery` | dataRecovery | 丢数补发：扫 data_lost 原样重发 MQTT（与 mqstt5 共享同一表） | config.yaml |
| `guards usr` | usrAgent | 有人串口电表采集：经有人云 MQTT 透传抄读，BCD 解析齐套上报 | config.toml |
| `guards zjhc` | zjhcAgent | 浙江弘倡三相表：TCP :8826 收表计数据，BCD 解析齐套上报 | config.yaml |
| `guards flux` | fluxAgent | 小时能耗上报：Influx 小时数据（degree/ep×CT）差值提交平台 | config.toml |
| `guards clearflux` | clearFluxAgent | Influx 清洗：空洞检测 + 线性插值补点 | config.toml |
| `guards nb` | nbAgent | NB 电表守护（**待迁移**） | - |
| `guards pid` | pidAgent | PID 温控（**待迁移**） | - |

运维工具（保留独立二进制，**待迁移**）：`dataFaker`（假数据）、`influxUtil`（在线状态查询，去掉私有库依赖）。

## 构建

```bash
go build -o guards.exe ./cmd/guards
# 查看全部子命令
guards --help
# 启动某服务（配置文件格式与旧版完全一致）
guards mqstt5 --conf=config.toml
```

## 目录结构

```
cmd/guards/          子命令入口（cobra）
internal/app/        各服务业务逻辑（每子命令一个包）
internal/pkg/        共享库：
  logx       zap + lumberjack 日志（兼容旧 glog 级别名）
  configx    viper 配置加载（toml/yaml）
  uircp      URICP/STT 协议编解码（原 3 份重复实现收敛）
  electx     BCD 电表协议解析（usr/zjhc 同源逻辑收敛）
  influxx    InfluxDB 1.x 长连接客户端（健康检查 + 自动重连）
  influxx3   InfluxDB 3.x 长连接客户端
  mqttx      autopaho（MQTT v5）统一封装
  mysqlx     database/sql + 自动重连
  redisx     go-redis/v9
  messagex   centrifuge 消息中心
config/              示例配置（取自各原服务线上配置）
```

## 依赖选型（vs 原实现）

| 领域 | 原 | 现 |
|---|---|---|
| 配置 | gf g.Cfg() / beego / 手写 | viper |
| 日志 | glog / beego / std log 混用 | zap + lumberjack |
| MQTT | paho v1 / autopaho / bq-mq(私有) | autopaho（v5 共享订阅）+ paho v1（usr/zjhc） |
| Redis | gf g.Redis() | go-redis/v9 |
| Influx | 4 份手写客户端 | influxx（1.x）+ influxx3（3.x） |
| CLI | 裸 main | cobra |
| 私有库 | bq-mq / bq-db | 已全部替换为公开库 |

## 迁移中修复的问题

1. **usrAgent 设备表 Value 未初始化**（nil map 导致 update 永不写入、永不上报）——与同源 zjhc 对齐修复
2. **BCD 电表解析帧长越界 panic**（畸形帧 data[20:23] 崩溃进程）——electx 加长度防御
3. **mqttx 回调注册时序**（OnPublishReceived 需在连接创建前设置）
4. 硬编码钉钉 webhook / 明文密码等（保留在示例配置中，部署时替换）

## 测试

```bash
go test ./...
```

覆盖：uircp 协议编解码（含线上真实报文样例）、BCD 电表解析（含畸形帧防御）、
能耗差值计算（时区窗口校验）、空洞检测与合法性校验、旧配置格式兼容解析。

## 后续工作（计划中）

- [ ] 迁移 `nb`（6500 行，nbe0923 协议解析为主）
- [ ] 迁移 `pid`（PID 温控 + ModbusTCP server）
- [ ] `dataFaker` / `influxUtil` 独立二进制
- [ ] ant / messier / v2-dirac 内部优化（第二阶段）
- [ ] 清理 iot-guards 遗留（mqSttAgent / fluxcsv2lp / influxFix 空目录 / clearFluxAgentAuto 残留）
