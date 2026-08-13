# AGENTS.md — <项目名>（从 team-standards/templates 复制生成）

> 本文件是项目内 AI 编码（ZCode）的入口。
> 团队规范唯一事实来源：`.team-standards/`（git submodule，指向 team-standards 仓库）。
> 铁律内联在本文件（保证 AI 第一时间看到），细目规范不复制、按索引加载。

## 安装方式（项目创建者做一次，开发者拉项目时自动生效）

```bash
# 项目创建时（在项目根目录执行）：
git submodule add <team-standards-仓库地址> .team-standards

# 开发者拉取本项目（带 submodule）：
git clone --recurse-submodules <项目地址>

# 已经 clone 了但 .team-standards 是空目录：
git submodule update --init --recursive

# 团队规范更新后，同步到本项目：
git submodule update --remote
```

> 若 `.team-standards/` 目录为空，说明 submodule 未初始化，执行上面的 `git submodule update --init --recursive`。

## 铁律（与 team-standards/AGENTS.md 同源）

1. **开工先读规范**：动工前读本文件 + 与任务相关的规范（见索引表）。
2. **质量门禁**：提交的代码必须通过 lint、类型检查、测试；不过门禁不得声称"已完成"。
3. **只做任务描述内的事**：发现范围外问题 → 记录并询问，不顺手改。
4. **不新增依赖**：除非任务明确要求；确有必要 → PR 说明用途与替代方案。
5. **契约先行**：涉及接口/数据格式 → 先改 OpenAPI spec 再改代码。
6. **高风险操作禁止**：清单见 `.team-standards/docs/dev-standards/ai-coding.md`。
7. **提交信息**：Conventional Commits（`feat:` `fix:` `chore:` `refactor:` `docs:` `test:`）。

## 团队规范索引（按需加载，触发才读）

| 指针（相对本项目根目录） | 何时读 |
|---|---|
| `.team-standards/docs/dev-standards/ai-coding.md` | 任何编码任务开工前 |
| `.team-standards/docs/dev-standards/api-contract.md` | 涉及接口、数据格式、错误码的任务 |
| `.team-standards/docs/dev-standards/backend-java.md` | 后端 Java 任务（前端项目删掉此行） |
| `.team-standards/docs/dev-standards/frontend.md` | 前端任务（后端项目删掉此行） |
| `.team-standards/docs/dev-standards/device-go.md` | 设备端 Go 任务（非设备端删掉此行） |
| `.team-standards/docs/dev-standards/git-workflow.md` | 分支、提交、PR、评审 |
| `.team-standards/docs/dev-standards/testing.md` | 写测试、改测试 |
| `.team-standards/docs/dev-standards/security.md` | 涉及鉴权、敏感数据、输入校验 |

> 按项目裁剪：本项目用不到的规范行直接删除，减少无效加载。

## 本项目特有（代码里看不出来的信息写这里，环境信息不重复）

- 技术栈与版本：`<Spring Boot 3.x / Vue 3 + TS / Go 1.22 …>`
- 本地启动：`<npm run dev / ./gradlew bootRun …>`
- 目录约定：`<src/main/java 分层 / src/ 结构 …>`
- 常用命令：`<构建、测试、lint、代码生成 …>`
- 常见坑：`<CI 缓存、端口冲突、mock 方式、本地依赖 …>`
