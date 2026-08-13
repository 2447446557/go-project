# -*- coding: utf-8 -*-
from docx import Document
from docx.shared import Pt, Cm, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.enum.table import WD_TABLE_ALIGNMENT, WD_ALIGN_VERTICAL
from docx.oxml.ns import qn
from docx.oxml import OxmlElement

out_path = r"c:\Users\Administrator\Desktop\系统服务说明-水电表数据链路.docx"
doc = Document()

for s in doc.sections:
    s.top_margin = Cm(2.2)
    s.bottom_margin = Cm(2.2)
    s.left_margin = Cm(2.5)
    s.right_margin = Cm(2.5)


def set_run_font(run, name="微软雅黑", size=11, bold=False, color=None):
    run.bold = bold
    run.font.size = Pt(size)
    run.font.name = name
    rPr = run._element.get_or_add_rPr()
    rFonts = rPr.get_or_add_rFonts()
    rFonts.set(qn("w:eastAsia"), name)
    if color:
        run.font.color.rgb = color


def add_para(text, size=11, bold=False, space_before=0, space_after=6, align=None, color=None):
    p = doc.add_paragraph()
    if align:
        p.alignment = align
    pf = p.paragraph_format
    pf.space_before = Pt(space_before)
    pf.space_after = Pt(space_after)
    pf.line_spacing = 1.35
    run = p.add_run(text)
    set_run_font(run, size=size, bold=bold, color=color)
    return p


def add_heading(text, level=1):
    # use paragraph with visual heading styles for consistent Chinese fonts
    size = {1: 16, 2: 13, 3: 11.5}.get(level, 11)
    before = {1: 14, 2: 10, 3: 8}.get(level, 6)
    color = RGBColor(0x1F, 0x4E, 0x79) if level <= 2 else RGBColor(0x2E, 0x75, 0xB6)
    return add_para(text, size=size, bold=True, space_before=before, space_after=6, color=color)


def shade_cell(cell, hex_color):
    tc = cell._tc
    tcPr = tc.get_or_add_tcPr()
    shd = OxmlElement("w:shd")
    shd.set(qn("w:fill"), hex_color)
    shd.set(qn("w:val"), "clear")
    tcPr.append(shd)


def set_cell_text(cell, text, bold=False, size=10, center=False, white=False):
    cell.text = ""
    p = cell.paragraphs[0]
    if center:
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.space_before = Pt(3)
    p.paragraph_format.space_after = Pt(3)
    run = p.add_run(text)
    set_run_font(run, size=size, bold=bold, color=RGBColor(255, 255, 255) if white else None)
    cell.vertical_alignment = WD_ALIGN_VERTICAL.CENTER


def add_table(headers, rows, col_widths=None):
    table = doc.add_table(rows=1 + len(rows), cols=len(headers))
    table.style = "Table Grid"
    table.alignment = WD_TABLE_ALIGNMENT.CENTER
    for i, h in enumerate(headers):
        set_cell_text(table.rows[0].cells[i], h, bold=True, size=10, center=True, white=True)
        shade_cell(table.rows[0].cells[i], "1F4E79")
    for ri, row in enumerate(rows):
        for ci, val in enumerate(row):
            set_cell_text(table.rows[ri + 1].cells[ci], str(val), size=9.5)
            if ri % 2 == 1:
                shade_cell(table.rows[ri + 1].cells[ci], "F2F2F2")
    if col_widths:
        for row in table.rows:
            for i, w in enumerate(col_widths):
                row.cells[i].width = Cm(w)
    doc.add_paragraph()
    return table


# Title
add_para(
    "水电表相关系统服务说明",
    size=20,
    bold=True,
    space_after=4,
    align=WD_ALIGN_PARAGRAPH.CENTER,
    color=RGBColor(0x1F, 0x4E, 0x79),
)
add_para(
    "汇报材料：有哪些服务 / 各自负责什么 / 数据如何判断处理",
    size=11,
    space_after=2,
    align=WD_ALIGN_PARAGRAPH.CENTER,
    color=RGBColor(0x66, 0x66, 0x66),
)
add_para(
    "说明范围：go-project 仓库内可部署服务；不含 Influx/MySQL/Redis 等外部中间件本体。",
    size=9,
    space_after=12,
    align=WD_ALIGN_PARAGRAPH.CENTER,
    color=RGBColor(0x88, 0x88, 0x88),
)

add_heading("一句话结论", 1)
add_para(
    "系统按「边缘采集 → MQTT 总线 → 实时入库 → 平台业务 / 后处理」运转。"
    "生产主链路约 11 个服务；另有运维清洗/上报工具与少量测试工具。"
    "数据能否入库，最关键闸口是 mqSttAgent5 的协议校验（含 MD5）；"
    "边缘 messier 还有物模型上下限等判断；平台侧做抄表单调性、小时上报与空洞清洗。",
    size=11,
    space_after=10,
)

# Q1
add_heading("一、都有哪些服务", 1)
add_heading("1.1 数据总览（简化）", 2)
add_para(
    "表计/现场设备 → messier / usrAgent / zjhcAgent / nbAgent（及 ant 第三方改写）"
    " → ant MQTT Broker → mqSttAgent5 → InfluxDB + Redis（失败可记 MySQL data_lost）"
    " → 其后由 fluxAgent（小时能耗提交）、clearFluxAgent*（清洗/异常）、v2-dirac（平台 API/策略/告警）"
    "消费已入库数据。",
    size=10.5,
    space_after=8,
)

add_heading("1.2 生产主链路（11 个）", 2)
add_table(
    ["序号", "服务", "路径", "典型入口"],
    [
        ["1", "messier", "messier/", "HTTP :9900 + 串口/Modbus"],
        ["2", "messier-server", "messier/server/", "HTTP :9901（独立进程，非网关内嵌）"],
        ["3", "ant", "ant/", "MQTT :1883 / WS :1882"],
        ["4", "ant/proxy", "ant/proxy/", "无业务监听（MQTT 桥接）"],
        ["5", "mqSttAgent5", "iot-guards/mqSttAgent5/", "MQTT 订阅（入库核心）"],
        ["6", "usrAgent", "iot-guards/usrAgent/", "MQTT 客户端"],
        ["7", "zjhcAgent", "iot-guards/zjhcAgent/", "TCP :8826"],
        ["8", "nbAgent", "iot-guards/nbAgent/", "TCP :8511、:8320"],
        ["9", "v2-dirac", "v2-dirac/", "HTTP :9200"],
        ["10", "pidAgent", "iot-guards/pidAgent/", "ModbusTCP :8502（控制，非抄表主链）"],
        ["11", "dataRecovery", "iot-guards/dataRecovery/", "扫 MySQL 丢数重发"],
    ],
    col_widths=[1.2, 3.2, 5.0, 6.0],
)

add_heading("1.3 运维 / 工具（约 8 个）", 2)
add_table(
    ["序号", "服务", "路径", "说明"],
    [
        ["12", "fluxAgent", "iot-guards/fluxAgent/", "小时能耗上报平台"],
        ["13", "clearFluxAgent", "iot-guards/clearFluxAgent/", "手动 Influx 空洞清洗"],
        ["14", "clearFluxAgentAuto", "iot-guards/clearFluxAgentAuto/", "自动清洗 + 异常 Web :8099"],
        ["15", "dataFaker", "iot-guards/dataFaker/", "假数据（测试）:9980"],
        ["16", "influxUtil/backend", "iot-guards/influxUtil/backend/", "Influx 辅助小工具"],
        ["17", "fluxcsv2lp", "iot-guards/fluxcsv2lp/", "CSV 转 Line Protocol"],
        ["18", "comqtt single/cluster", "ant/comqtt/.../cmd/", "上游 Broker；现网一般用 ant"],
        ["—", "mqSttAgent（遗留）", "iot-guards/mqSttAgent/", "旧入库，已被 mqSttAgent5 替代"],
    ],
    col_widths=[1.2, 3.5, 5.0, 5.7],
)

add_heading("1.4 外部依赖（本仓不部署）", 2)
add_para(
    "InfluxDB、MySQL、Redis、Centrifugo、NSQ、Kapacitor、平台业务 API（如 :9500）等。",
    size=10.5,
    space_after=10,
)

# Q2
add_heading("二、服务都负责干什么，主要逻辑是什么", 1)

services_q2 = [
    (
        "1. messier — 16 口边缘物联网关",
        "现场轮询表计/传感器，物模型解析与报警，管理 UI，MQTT 上报；提供 ModbusTCP Server 供 PLC 读缓存/写控制。",
        "加载采集配置 → 周期读变量 → 组帧发送 → 收包解析 → 校验通过才更新 → 定时/条件上报拼 STT → MQTT；PLC 经 Modbus 映射读写。",
    ),
    (
        "2. messier-server — 网关配套后台",
        "插件市场、软件包发布、权限管理等。目录在 messier/server，但需单独编译运行（:9901）。",
        "HTTP CRUD + 鉴权；不参与抄表数据面。",
    ),
    (
        "3. ant — MQTT Broker",
        "自建 MQTT 总线；发布钩子把第三方协议改成统一 realTimeData。",
        "鉴权/存储 → 收发主题 → OnPublish 改写（如银晖/什锦文化）→ 订阅方消费。",
    ),
    (
        "4. ant/proxy — MQTT 桥",
        "两 Broker 间按配置主题转发。",
        "多客户端订阅 → 对端重发。",
    ),
    (
        "5. mqSttAgent5 — 实时入库核心",
        "共享订阅实时主题，解析 STT/URICP，写 Influx（可双写）+ Redis 最新值。",
        "收包 → CRC/格式校验 → 按 channel 排队批量写 → Influx/Redis；失败可记 data_lost。",
    ),
    (
        "6. usrAgent — 有人串口电表",
        "经 USR 透明传输查询电表寄存器，字段齐套后发 realTimeData。",
        "定时发查询帧 → MQTT 收回复 → 按 DI 解析 → ep 到齐上报。",
    ),
    (
        "7. zjhcAgent — 浙江弘倡三相表",
        "TCP 收表计数据，解析后 MQTT 上报。",
        "监听 :8826 → 心跳/上传解析 → 字段齐套 → realTimeData。",
    ),
    (
        "8. nbAgent — NB 电表守护",
        "TCP 接 NB 表心跳与召测；可选 XHYB HTTP 抄表（默认未启用）。",
        "心跳解码 → HTTP Checkin 平台拿指令 → 执行读写 → 结果回传/NSQ。",
    ),
    (
        "9. v2-dirac — 设备层平台 API",
        "手工/接口抄表、月表汇聚、策略控制、告警、网关注册/安装/控制 MQTT。",
        "遥测不经此入库（靠 mqStt）；API 写入/分摊 Influx + channel_value；Cron 汇总与策略；MQTT 只管控制面。",
    ),
    (
        "10. pidAgent — PID 控制",
        "读过程量、算 PID、经 Modbus 给执行器。",
        "定时控制环 + Modbus 寄存器暴露参数；非水电表抄表主链。",
    ),
    (
        "11. dataRecovery — 丢数补发",
        "把入库失败记录重发 MQTT，再走 mqStt 入库。",
        "扫 data_lost → 原 topic/payload 发布 → 更新状态。",
    ),
    (
        "12. fluxAgent — 小时能耗上报",
        "从 Influx {channel}_hour 算小时用量，HTTP 提交平台。",
        "list 通道 → 读小时点 → degree 或 ep×CT → 时间窗校验 → submit。",
    ),
    (
        "13–14. clearFluxAgent / Auto — 清洗与异常",
        "空洞线性补点；Auto 另做增速/毛刺/3σ/IQR 检测与按日追溯。",
        "SETUP1/2/3 扫空洞 → ep/degree 合法 → 删中补点；Web 扫描可落 anomaly_* 表。",
    ),
    (
        "15–17. 工具类",
        "dataFaker / influxUtil / fluxcsv2lp。",
        "假数据、Influx 辅助、CSV 转 LP；不参与生产取数闭环。",
    ),
]

for title, duty, logic in services_q2:
    add_heading(title, 2)
    p = doc.add_paragraph()
    p.paragraph_format.space_after = Pt(2)
    r1 = p.add_run("负责：")
    set_run_font(r1, size=10.5, bold=True, color=RGBColor(0x1F, 0x4E, 0x79))
    r2 = p.add_run(duty)
    set_run_font(r2, size=10.5)
    p2 = doc.add_paragraph()
    p2.paragraph_format.space_after = Pt(6)
    r3 = p2.add_run("主逻辑：")
    set_run_font(r3, size=10.5, bold=True, color=RGBColor(0x1F, 0x4E, 0x79))
    r4 = p2.add_run(logic)
    set_run_font(r4, size=10.5)

# Q3
add_heading("三、每个服务的详细逻辑：数据如何判断与处理", 1)
add_para("按「进入 → 判断 → 输出」说明。重点是：谁留下、谁丢弃、依据是什么。", size=10.5, space_after=8)

add_heading("3.1 messier（边缘判断最密）", 2)
add_para("进入：周期轮询 → Lua 组帧 → RS485/TCP/IEC104 → 收包解析。", size=10.5)
add_para("判断（失败则值不写入属性，并报警）：", size=10.5, bold=True, space_before=4)
add_table(
    ["规则", "含义"],
    [
        ["空包 / 解析失败", "本轮无效"],
        ["Min / Max", "超物模型范围 → 丢弃"],
        ["Step", "相对上次跳变过大 → 丢弃"],
        ["Trend / Rate", "趋势或变化率异常 → 丢弃"],
        ["字符串长度", "超限 → 丢弃"],
        ["1h 通量", "超阈值 → 丢弃"],
        ["CT", "有变比先乘再比较"],
        ["离线", "约 3×采集周期无更新 → 发 offline"],
    ],
    col_widths=[4, 11.5],
)
add_para(
    "输出：定时/条件上报 → HX01,stt[:projectId]:channel:k,v;...:timestamp:md5 → MQTT。"
    "ModbusTCP 给 PLC 的是已缓存合法值。",
    size=10.5,
    space_after=8,
)

add_heading("3.2 usrAgent / zjhcAgent", 2)
for line in [
    "进入：查询帧 / TCP 自定义上传。",
    "判断：① 剥 0xFE，长度不足丢弃；② 按 DI 解析 BCD×倍率；③ 缓存 U/I/P/PF/ep 等；"
    "④ 必须收到 ep 且字段齐全才上报，否则继续等；⑤ TX 有 CRC，RX 一般不复核。",
    "输出：bq00,stt:channel:...:tsp:md5 → MQTT realTimeData。",
]:
    add_para(line, size=10.5, space_after=3)

add_heading("3.3 nbAgent", 2)
add_para(
    "nbe0923（现行）：等心跳（约 305s）→ 帧长 23/52 判断单相/三相，全 F 地址丢弃 → ACK → "
    "HTTP Checkin 拿指令 → 召测 → 结果回传/NSQ。帧校验和字段接收侧基本不重算。",
    size=10.5,
    space_after=3,
)
add_para(
    "restXHYB（代码在、默认未启）：登录外网平台 → ReadMeter/控阀/冻结 → 结果回平台。",
    size=10.5,
    space_after=8,
)

add_heading("3.4 ant Hook（第三方改写）", 2)
add_para(
    "以银晖为例：解析 JSON；仅 read 进解析；帧长约束（如 AC360 须特定长度）；"
    "属性攒齐才改写为 bq00,stt 并改主题为 realTimeData。不齐则不完整上报。",
    size=10.5,
    space_after=8,
)

add_heading("3.5 mqSttAgent5（入库总闸，最关键）", 2)
add_para("这是全链路「能不能进库」的核心判断：", size=10.5, bold=True, space_after=4)
add_table(
    ["步骤", "规则", "失败处理"],
    [
        ["1", "段数 5 或 6：version[:prj]:channel:data:tsp:crc", "丢弃"],
        ["2", "MD5：去掉末 8 hex，对前缀取 MD5 的 [2:10] 比对", "整包丢弃"],
        ["3", "version 为 HX01,stt 或 bq00,stt", "丢弃"],
        ["4", "channel 非空；data 含逗号且够长", "丢弃"],
        ["5", "k,v; 解析；st/sc/sf/fa_co 整型，其余浮点", "部分字段给默认值"],
        ["6", "按 topic：offline / online / 实时分支", "online 常不写时序"],
    ],
    col_widths=[1.5, 10, 4],
)
add_para(
    "输出：Influx → Redis data:real:{channel}；失败可写 MySQL。空字段值通常只告警，不整包丢。",
    size=10.5,
    space_after=8,
)

add_heading("3.6 v2-dirac", 2)
add_para(
    "控制 MQTT（非遥测）：register / install / control / heart → 写库；不解析 realTimeData。",
    size=10.5,
    space_after=3,
)
add_para("抄表 API /api/v1/read：", size=10.5, bold=True)
for line in [
    "单调性：有值时要求 next ≥ current ≥ pre（value、ep）；",
    "不分摊：插单点 + 异步月表；",
    "分摊：按分钟把增量铺满区间再写；",
    "删除：按前后抄表窗口清理 raw/minute/hour 等。",
]:
    add_para("• " + line, size=10.5, space_after=2)
add_para("Cron 判断：", size=10.5, bold=True, space_before=4)
add_table(
    ["任务", "判断"],
    [
        ["Redis→月表", "点过旧（约>5min）跳过；sc==1 离线跳过；value==0 跳过"],
        ["策略", "Redis 须在延迟内，否则试 Influx 末点，再无则条件失败"],
        ["告警", "Kapacitor：channel 字段与阈值比较"],
    ],
    col_widths=[3.5, 12],
)

add_heading("3.7 fluxAgent", 2)
for line in [
    "list 通道 + hours_without_data；",
    "缺小时多时：CQ first(ep) INTO {ch}_hour fill(linear)；",
    "读相邻小时点：优先 degree，否则 ep×CT；Value = End − Start；",
    "时间必须落在期望整点窗，否则拒报；",
    "submit 提交平台。不读表，只读已 CQ 的小时数据。",
]:
    add_para("• " + line, size=10.5, space_after=2)

add_heading("3.8 clearFluxAgent / Auto", 2)
add_para("清洗：", size=10.5, bold=True)
for line in [
    "相邻间隔 >1h → 候选空洞；",
    "Auto：超过 maxGapHours（默认 48）不补；",
    "ep/degree：两端非 0 且 start≤end（两字段都有则都要过）；",
    "开区间删除 → 每小时 +1s 线性插值；",
    "Auto：预检→备份→删→插；失败回滚；dryRun 不写；",
    "SETUP1 当天 / SETUP2 跨零点前 / SETUP3 跨 23 点后。",
]:
    add_para("• " + line, size=10.5, space_after=2)
add_para("Auto 检测（默认可不改采集原数据）：", size=10.5, bold=True, space_before=4)
add_table(
    ["类型", "判断"],
    [
        ["gap", "同清洗空洞规则"],
        ["rate", "有效段（≥60s 且 ≤1h）增速 > 中位数×k"],
        ["spike", "中点偏离邻域线性预期"],
        ["sigma3", "value 超出 μ±kσ"],
        ["iqr", "value 超出 Q1±1.5IQR"],
    ],
    col_widths=[3, 12.5],
)
add_para("未扫完或 Influx 拉取失败：不写入 anomaly 追溯表。", size=10.5, space_after=8)

add_heading("3.9 dataRecovery / 工具类", 2)
add_para(
    "dataRecovery：无业务计算，原样重发失败包，再经 mqStt 闸门。"
    "pidAgent：过程量→PID→输出。"
    "dataFaker / influxUtil / fluxcsv2lp：模拟与运维辅助，无生产判断闭环。",
    size=10.5,
    space_after=10,
)

add_heading("四、对照小结：谁决定数据对不对", 1)
add_table(
    ["阶段", "服务", "核心判断"],
    [
        ["现场采集", "messier", "物模型上下限 / 阶跃 / 变化率"],
        ["专有协议", "usr / zjhc / ant Hook", "帧长、字段齐套、ep 齐才报"],
        ["NB", "nbAgent", "心跳帧型、平台指令闭环"],
        ["入库（最关键）", "mqSttAgent5", "STT MD5 + 格式校验"],
        ["业务抄表", "v2-dirac", "读数单调、分摊、Redis 时效"],
        ["小时上报", "fluxAgent", "小时点与时间窗、degree 或 ep×CT"],
        ["清洗异常", "clearFlux*", ">1h 空洞、累计合法、统计离群"],
    ],
    col_widths=[3.2, 4.5, 7.8],
)

add_heading("附：发送建议", 1)
add_para(
    "本文可直接作为领导汇报材料。"
    "建议阅读路径：① 先看「一句话结论」与「第一节服务清单」；"
    "② 再看第二节职责；③ 需要深入时再翻第三节判断细则与第四节对照表。"
    "若只需概览，可只发第一、二节与第四节。",
    size=10.5,
    space_after=6,
)

doc.save(out_path)
print("saved:", out_path)
