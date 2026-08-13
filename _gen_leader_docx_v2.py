# -*- coding: utf-8 -*-
"""领导汇报版：技术框架清晰，不过度展开实现细节。不含 clearFluxAgentAuto。"""
from docx import Document
from docx.shared import Pt, Cm, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.enum.table import WD_TABLE_ALIGNMENT, WD_ALIGN_VERTICAL
from docx.oxml.ns import qn
from docx.oxml import OxmlElement

out_path = r"c:\Users\Administrator\Desktop\新建 DOCX 文档.docx"
backup_path = r"c:\Users\Administrator\Desktop\系统服务说明-领导汇报版.docx"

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
    if align is not None:
        p.alignment = align
    pf = p.paragraph_format
    pf.space_before = Pt(space_before)
    pf.space_after = Pt(space_after)
    pf.line_spacing = 1.3
    run = p.add_run(text)
    set_run_font(run, size=size, bold=bold, color=color)
    return p


def add_h(text, level=1):
    size = {1: 16, 2: 12.5, 3: 11}.get(level, 11)
    before = {1: 12, 2: 9, 3: 6}.get(level, 4)
    color = RGBColor(0x1F, 0x4E, 0x79) if level == 1 else RGBColor(0x2E, 0x75, 0xB6)
    return add_para(text, size=size, bold=True, space_before=before, space_after=5, color=color)


def shade_cell(cell, hex_color):
    tcPr = cell._tc.get_or_add_tcPr()
    shd = OxmlElement("w:shd")
    shd.set(qn("w:fill"), hex_color)
    shd.set(qn("w:val"), "clear")
    tcPr.append(shd)


def set_cell(cell, text, bold=False, size=9.5, center=False, white=False):
    cell.text = ""
    p = cell.paragraphs[0]
    if center:
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    p.paragraph_format.space_before = Pt(2)
    p.paragraph_format.space_after = Pt(2)
    run = p.add_run(text)
    set_run_font(run, size=size, bold=bold, color=RGBColor(255, 255, 255) if white else None)
    cell.vertical_alignment = WD_ALIGN_VERTICAL.CENTER


def add_table(headers, rows, widths=None, header_color="1F4E79"):
    t = doc.add_table(rows=1 + len(rows), cols=len(headers))
    t.style = "Table Grid"
    t.alignment = WD_TABLE_ALIGNMENT.CENTER
    for i, h in enumerate(headers):
        set_cell(t.rows[0].cells[i], h, bold=True, size=9.5, center=True, white=True)
        shade_cell(t.rows[0].cells[i], header_color)
    for ri, row in enumerate(rows):
        for ci, v in enumerate(row):
            set_cell(t.rows[ri + 1].cells[ci], str(v), size=9)
            if ri % 2 == 1:
                shade_cell(t.rows[ri + 1].cells[ci], "F2F2F2")
    if widths:
        for row in t.rows:
            for i, w in enumerate(widths):
                row.cells[i].width = Cm(w)
    doc.add_paragraph()
    return t


# ===== 标题 =====
add_para("水电表系统服务说明", size=18, bold=True, space_after=3,
         align=WD_ALIGN_PARAGRAPH.CENTER, color=RGBColor(0x1F, 0x4E, 0x79))
add_para("服务清单 · 职责与主逻辑 · 入库前后数据清洗 · 判断处理框架", size=11, space_after=10,
         align=WD_ALIGN_PARAGRAPH.CENTER, color=RGBColor(0x66, 0x66, 0x66))

# ===== 总览 =====
add_h("一、总体技术框架", 1)
add_para(
    "系统采用分层架构：边缘采集 → 消息总线 → 实时入库 → 业务平台 / 数据运维。"
    "表计数据先在现场或接入侧完成采集与初步校验，经 MQTT 汇聚后，由入库服务写入时序库与缓存；"
    "平台侧提供抄表、策略、告警等业务能力；运维侧对已入库数据进行清洗、补报与质量处理。",
    size=10.5, space_after=6)
add_para("数据主链路（简化）：", size=10.5, bold=True, space_after=2)
add_para(
    "表计设备 → 采集服务（messier / usrAgent / zjhcAgent / nbAgent 等）"
    " → MQTT Broker（ant） → 入库服务（mqSttAgent5） → InfluxDB + Redis"
    " → 平台（v2-dirac）及运维工具（fluxAgent、clearFluxAgent、dataRecovery 等）。",
    size=10.5, space_after=8)
add_para(
    "说明：ant 负责消息中转，不落库；真正写入 InfluxDB/Redis 的是 mqSttAgent5。"
    "messier-server 是网关配套后台，与抄表数据面无关。",
    size=10, space_after=10, color=RGBColor(0x55, 0x55, 0x55))

# ===== Q1 =====
add_h("二、都有哪些服务", 1)

add_h("2.1 生产主链路", 2)
add_table(
    ["层级", "服务", "一句话定位"],
    [
        ["边缘采集", "messier", "通用物联网关：轮询、物模型校验、MQTT 上报"],
        ["边缘采集", "usrAgent", "有人串口方案电表采集"],
        ["边缘采集", "zjhcAgent", "浙江弘倡三相电表 TCP 采集"],
        ["边缘采集", "nbAgent", "NB-IoT 电表 TCP 接入与平台召测"],
        ["消息总线", "ant", "自建 MQTT Broker（可改写第三方主题）"],
        ["消息桥接", "ant/proxy", "双 Broker 之间转发（可选）"],
        ["实时入库", "mqSttAgent5", "订阅 MQTT，校验后写入 Influx + Redis"],
        ["业务平台", "v2-dirac", "抄表 API、汇聚、策略、告警、设备控制"],
        ["丢数恢复", "dataRecovery", "入库失败记录重发"],
        ["配套后台", "messier-server", "插件/软件包管理（独立进程）"],
        ["控制旁路", "pidAgent", "PID 控制（非水电抄表主链）"],
    ],
    widths=[2.8, 3.5, 9.2],
)

add_h("2.2 运维与工具", 2)
add_table(
    ["类型", "服务", "一句话定位"],
    [
        ["能耗上报", "fluxAgent", "从 Influx 小时数据算用量并提交平台"],
        ["数据清洗", "clearFluxAgent", "入库后修复时序空洞（删脏区间 + 线性补点）"],
        ["遗留", "mqSttAgent", "旧入库服务，已被 mqSttAgent5 替代"],
        ["工具", "dataFaker / influxUtil / fluxcsv2lp", "模拟数据、状态查询、格式转换"],
    ],
    widths=[2.5, 4.5, 8.5],
)

add_h("2.3 外部依赖（本仓不部署）", 2)
add_para("InfluxDB（时序）、Redis（实时缓存）、MySQL、以及平台业务 API 等。", size=10.5, space_after=10)

# ===== 清洗专章（用户重点） =====
add_h("三、入库前后数据清洗（重点标明）", 1)
add_para(
    "本章单独标出「入库前」与「入库后」相关项目及逻辑框架。"
    "入库分界点以 mqSttAgent5 写入 InfluxDB 为准。",
    size=10.5, space_after=8)

add_h("3.1 总览对照", 2)
add_table(
    ["阶段", "项目", "清洗/判断性质", "是否改写 Influx 原数据"],
    [
        ["入库前", "messier", "业务级物模型校验：超限、跳变、变化率等，不通过丢点", "否（尚未入库）"],
        ["入库前", "usrAgent / zjhcAgent", "接入完整性门槛：关键字段齐全才上报", "否"],
        ["入库前", "nbAgent", "报文/CRC 等接入校验，合法后进入上报链路", "否"],
        ["入库前（总闸）", "mqSttAgent5", "协议与格式校验；失败整包不入库", "否（校验失败不写）"],
        ["入库后", "clearFluxAgent", "扫描空洞 → 校验累计值合法 → 删脏区间 → 线性补点写回", "是"],
        ["入库后（衍生）", "fluxAgent", "读小时聚合算能耗；缺小时可触发补算上报", "否（不改原始通道点）"],
        ["补入库", "dataRecovery", "从丢数表重发 MQTT，再次走入库校验", "间接（补写，非清洗）"],
    ],
    widths=[2.6, 3.4, 6.2, 3.4],
    header_color="2E75B6",
)

add_h("3.2 入库前：拦脏数据，尽量不让坏点进库", 2)
add_para(
    "入库前的「清洗」本质是判断与拦截：不改历史库，而是决定「这点发不发、这包进不进」。",
    size=10.5, space_after=6)

items_pre = [
    ("messier（核心业务校验）",
     "边缘通用网关，物模型驱动的数据质量第一道关。",
     "采集解析与换算后，按物模型做范围、跳变、趋势/变化率等检查；"
     "不通过则丢弃该点并告警，通过才缓存并 MQTT 上报。业务级清洗主要在这里完成。"),
    ("usrAgent / zjhcAgent（完整性门槛）",
     "专用电表采集，保证上报报文可用。",
     "协议解析后要求关键累计字段齐全才封装上报；缺字段则不上报。"
     "不做 ep/degree 等业务值合理性深度校验。"),
    ("nbAgent（接入校验）",
     "NB-IoT 电表 TCP 接入。",
     "报文长度/校验等通过后，再走报到与上报；超时可判离线。"
     "同样偏接入正确性，不做深度业务清洗。"),
    ("mqSttAgent5（入库总闸）",
     "实时入库唯一主写服务。",
     "订阅实时主题 → 协议/格式校验 → 通过则写 Influx + 刷新 Redis；"
     "校验失败整包丢弃。Influx 不可用时可记入丢数表，供后续补入库。"
     "注意：部分空字段仅告警仍可能入库，业务脏点更多依赖上游 messier 拦住。"),
]

for name, duty, logic in items_pre:
    add_h(name, 3)
    p = doc.add_paragraph()
    p.paragraph_format.space_after = Pt(1)
    r = p.add_run("职责：")
    set_run_font(r, size=10.5, bold=True, color=RGBColor(0x1F, 0x4E, 0x79))
    r2 = p.add_run(duty)
    set_run_font(r2, size=10.5)
    p2 = doc.add_paragraph()
    p2.paragraph_format.space_after = Pt(6)
    r3 = p2.add_run("清洗/判断逻辑：")
    set_run_font(r3, size=10.5, bold=True, color=RGBColor(0x1F, 0x4E, 0x79))
    r4 = p2.add_run(logic)
    set_run_font(r4, size=10.5)

add_h("3.3 入库后：对已落库数据做修复与补算", 2)
add_para(
    "入库后的清洗，是对 Influx 中已有时序做扫描与修复，或对失败入库做补发。",
    size=10.5, space_after=6)

items_post = [
    ("clearFluxAgent（入库后主清洗）",
     "时序空洞修复工具（现有项目）。",
     "按项目/通道读 Influx → 识别相邻点间隔过大的空洞 →"
     "校验累计值（如电量）非零且大致单调合法 → 删除脏区间 → 按时间线性插值补整点写回。"
     "可覆盖当天、跨日零点、晚间异常等场景配置。这是「改库」意义上的清洗主服务。"),
    ("fluxAgent（小时能耗衍生，非改原通道）",
     "从小时聚合数据计算用量并上报平台。",
     "读 Influx 小时表 → 校验时间窗口 → 按累计差值算用量 → 提交业务平台；"
     "缺小时时可触发补算。它处理聚合层能耗，一般不直接改写原始通道点。"),
    ("dataRecovery（补入库，非质量清洗）",
     "入库失败消息的重发恢复。",
     "轮询丢数表 → 按原主题重发 MQTT → 再次进入 mqSttAgent5 校验入库。"
     "解决的是「丢了要补进」，不是「脏点怎么修」。"),
]

for name, duty, logic in items_post:
    add_h(name, 3)
    p = doc.add_paragraph()
    p.paragraph_format.space_after = Pt(1)
    r = p.add_run("职责：")
    set_run_font(r, size=10.5, bold=True, color=RGBColor(0x1F, 0x4E, 0x79))
    r2 = p.add_run(duty)
    set_run_font(r2, size=10.5)
    p2 = doc.add_paragraph()
    p2.paragraph_format.space_after = Pt(6)
    r3 = p2.add_run("清洗/判断逻辑：")
    set_run_font(r3, size=10.5, bold=True, color=RGBColor(0x1F, 0x4E, 0x79))
    r4 = p2.add_run(logic)
    set_run_font(r4, size=10.5)

add_para(
    "一句话区分：入库前靠 messier（业务）+ mqSttAgent5（协议）把关；"
    "入库后靠 clearFluxAgent 修空洞；dataRecovery 只补发失败包。",
    size=10.5, bold=True, space_after=10, color=RGBColor(0xC0, 0x39, 0x2B))

# ===== Q2 其余服务 =====
add_h("四、其他服务职责与主逻辑", 1)
add_para("下列服务不承担主清洗职责，但属于主链路或业务侧。", size=10, space_after=6, color=RGBColor(0x55, 0x55, 0x55))

items = [
    ("ant", "MQTT 消息中枢。",
     "接收各采集端报文并分发给订阅方；部分第三方主题在转发前改写成统一实时主题。一般不做业务对错判断。"),
    ("v2-dirac", "设备与能源业务平台。",
     "提供抄表与实时写入 API、月表汇聚、策略与告警；手工/接口抄表校验读数单调；"
     "汇聚时会跳过过旧、离线、零值等无效点。不承担遥测主入库。"),
    ("messier-server / pidAgent / 工具类", "配套或旁路。",
     "messier-server 管插件后台；pidAgent 做控制回路；dataFaker/influxUtil/fluxcsv2lp 为测试运维小工具。"),
]

for name, duty, logic in items:
    add_h(name, 3)
    p = doc.add_paragraph()
    p.paragraph_format.space_after = Pt(1)
    r = p.add_run("职责：")
    set_run_font(r, size=10.5, bold=True, color=RGBColor(0x1F, 0x4E, 0x79))
    r2 = p.add_run(duty)
    set_run_font(r2, size=10.5)
    p2 = doc.add_paragraph()
    p2.paragraph_format.space_after = Pt(6)
    r3 = p2.add_run("主逻辑：")
    set_run_font(r3, size=10.5, bold=True, color=RGBColor(0x1F, 0x4E, 0x79))
    r4 = p2.add_run(logic)
    set_run_font(r4, size=10.5)

# ===== Q3 =====
add_h("五、数据如何判断与处理（框架级）", 1)
add_para(
    "数据处理可以看成四道关：边缘初检 → 入库总闸 → 业务规则 → 入库后质量运维。"
    "与第三章对应：①②属入库前，④属入库后。",
    size=10.5, space_after=8)

add_h("5.1 四道判断关卡", 2)
add_table(
    ["关卡", "主要服务", "判断框架（拦什么）", "通过后去哪"],
    [
        ["① 边缘初检", "messier 等采集端", "超限、异常跳变、不完整、离线等", "合法值才上报 MQTT"],
        ["② 入库总闸", "mqSttAgent5", "报文格式、完整性校验", "写入 Influx + Redis"],
        ["③ 业务规则", "v2-dirac / fluxAgent", "抄表单调性、分摊、时间窗、离线/过期", "业务表/小时能耗/策略告警"],
        ["④ 质量运维", "clearFluxAgent", "长时间空洞 + 累计值合法性", "删脏区间并线性补点写回"],
    ],
    widths=[2.4, 3.2, 6.2, 3.8],
)

add_h("5.2 各层判断要点", 2)

add_h("边缘采集层（入库前）", 3)
add_para(
    "messier：按物模型做范围、跳变、变化率等检查，不通过则丢弃该点并告警；长时间无更新判离线。"
    "usr/zjhc：关键累计值到齐才上报。"
    "nbAgent：按连接/心跳与平台指令闭环；侧重接入正确性。",
    size=10.5, space_after=6)

add_h("消息与入库层（入库前总闸）", 3)
add_para(
    "ant：主要做转发与主题归一。"
    "mqSttAgent5：统一校验实时报文能否入库；校验失败整包丢弃；成功则写时序库并更新实时缓存。"
    "这是全链路最关键的「进不进库」闸口。",
    size=10.5, space_after=6)

add_h("业务平台层", 3)
add_para(
    "v2-dirac：手工/接口抄表校验读数单调；汇聚时跳过过旧、离线、零值等无效点；策略/告警基于阈值。"
    "fluxAgent：只处理已形成的小时数据，校验时间窗口后提交能耗。",
    size=10.5, space_after=6)

add_h("运维质量层（入库后）", 3)
add_para(
    "clearFluxAgent：对相邻点间隔过大的空洞，在累计值合法前提下，删除脏区间并线性补点写回 Influx。"
    "dataRecovery：只负责把入库失败的报文重新推入链路，不做质量形态修复。",
    size=10.5, space_after=10)

# ===== 总结 =====
add_h("六、汇报对照小结", 1)
add_table(
    ["领导关心的问题", "结论"],
    [
        ["有哪些服务？", "采集 4+、总线 ant、入库 mqSttAgent5、平台 v2-dirac，外加 clearFluxAgent / fluxAgent / dataRecovery 等运维服务"],
        ["入库前谁清洗？", "messier（业务物模型）为主；usr/zjhc/nb 做接入完整性；mqSttAgent5 做协议入库总闸"],
        ["入库后谁清洗？", "clearFluxAgent 修空洞并补点写回；fluxAgent 做小时能耗衍生；dataRecovery 补发失败包"],
        ["最关键一环？", "mqSttAgent5 决定能否进库；业务脏点主要靠 messier 提前拦住，事后靠 clearFluxAgent 修"],
    ],
    widths=[4.5, 11],
)

add_para(
    "建议阅读：先看第一、三、六节建立框架，再按需看第四、五节。"
    "5 分钟汇报可讲：「入库前 messier+mqStt 把关，入库后 clearFlux 修空洞」。",
    size=10, space_after=4, color=RGBColor(0x55, 0x55, 0x55))

try:
    doc.save(out_path)
    print("saved primary", out_path)
except Exception as e:
    print("primary save failed", e)

doc.save(backup_path)
print("saved backup", backup_path)

doc.save(r"c:\Users\Administrator\Desktop\Leader-Report-System-Services.docx")
print("saved english name")
