# 团队开发规范（Team Standards）

> 本仓库是团队开发规范的**唯一事实来源**（single source of truth）。
> 所有项目仓库通过各自的 `AGENTS.md`（一行指针链接回本仓库）引用本体系，**禁止复制粘贴内容**到项目里，防止多份副本漂移。

## 使用方式

| 读者 | 入口 |
|---|---|
| **AI 编码工具（ZCode）** | 项目仓库根目录的 `AGENTS.md` → 铁律 + 规范索引指针 |
| **人（开发者）** | 本 `README.md` 文档地图 + `CONTRIBUTING.md` |
| **评审人** | `docs/dev-standards/` 下对应模块的规范 |

## 文档地图

```
team-standards/
├── README.md                  ← 你在这里：文档地图
├── AGENTS.md                  ← AI 宪法：铁律 + 指针（项目仓库引用此文件）
├── CONTRIBUTING.md            ← 人看的协作流程入口
└── docs/
    ├── dev-standards/         ← 规范细目（按分支拆，按需加载）
    │   ├── ai-coding.md       ★ 已填充：AI 编码专项规范
    │   ├── api-contract.md    ★ 已填充：前后端/设备端契约规范
    │   ├── git-workflow.md      占位：Git 工作流与评审流程
    │   ├── frontend.md          占位：前端规范（Vue/React 待定）
    │   ├── backend-java.md      占位：后端 Java 规范
    │   ├── device-go.md         占位：设备端 Go 规范
    │   ├── testing.md           占位：测试规范
    │   └── security.md          占位：安全规范
    ├── adr/                   ← 架构决策记录（含模板）
    └── api/                   ← OpenAPI 契约文件管理（spec 即事实来源）
```

## 在项目中如何使用（不要复制全套规范到各项目）

每个项目（前端 / 后端 Java / 设备端 Go）用 **git submodule** 挂载本仓库，只放一个入口文件：

```
web-frontend\                    ← 开发者只拉自己的项目，规范自动跟来
├── .team-standards\             ← submodule → 指向本仓库（唯一事实来源）
│   ├── AGENTS.md
│   └── docs\dev-standards\...
├── AGENTS.md                    ← 入口：铁律 + 指针指向 .team-standards/
└── src\...
```

1. **项目创建时（做一次）**：`git submodule add <本仓库地址> .team-standards`，再从 `templates/project-agents-template.md` 复制 AGENTS.md 并填写"本项目特有"。
2. **开发者拉取项目**：`git clone --recurse-submodules <项目地址>`；已 clone 的补 `git submodule update --init --recursive`。
3. **每次开发**：ZCode 打开项目时自动读取项目根目录的 AGENTS.md → 铁律生效；按任务类型触发索引表，按需加载 `.team-standards/` 下的规范。
4. **团队标准更新**：各项目执行 `git submodule update --remote` 一条命令同步，无需逐文件更新。
5. **人的使用**：新人 onboarding 读一遍本 README + CONTRIBUTING；日常开发按需查阅对应规范，不需要背诵。
6. **monorepo 场景**：规范目录直接放 monorepo 根目录，子项目 AGENTS.md 向上引用（`../docs/...`），无需 submodule。

## 维护规则

1. **单一事实来源**：同一规则只在一处定义，其他文件用指针引用，不复制。
2. **规范尽量工具化**：lint / 类型检查 / CI 能强制的，不写进文档；文档只写"工具管不住的约定"（原因、边界、坑）。
3. **过时清理**：每季度复审一次本体系，删除无人遵守的条目（要么工具化，要么删掉）。
4. **变更流程**：修改任何规范 → 走 PR，由规范负责人 review，注明变更影响面。
