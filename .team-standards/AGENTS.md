# AGENTS.md — 团队 AI 编码宪法

> 本文件是团队开发规范的**唯一事实来源**入口。
> 各项目仓库的 AGENTS.md 应保持同源：内容与此一致，或一行链接指向本文件。
> 铁律之外的一切细节不写在这里，按需从下方索引加载。

## 铁律（违反 = PR 不合格）

1. **开工先读规范**：动工前读本文件 + 与任务相关的规范（见索引表）。
2. **质量门禁**：提交的代码必须通过 lint、类型检查、测试；不过门禁不得声称"已完成"。
3. **只做任务描述内的事**：发现描述之外的问题（bug、更优方案）→ 记录并询问，不顺手改、不顺手重构。
4. **不新增依赖**：除非任务明确要求；确有需要 → 在 PR 中说明用途与替代方案。
5. **契约先行**：改动涉及接口/数据格式 → 先改 `docs/dev-standards/api-contract.md` 或对应 OpenAPI spec，再改实现代码。
6. **高风险操作禁止**：AI 可执行与禁止执行的操作清单见 `docs/dev-standards/ai-coding.md`。
7. **提交信息**：遵循 Conventional Commits（`feat:` `fix:` `chore:` `refactor:` `docs:` `test:`）。

## 规范索引（按需加载，未触发不提前读）

| 指针 | 何时读 |
|---|---|
| `docs/dev-standards/ai-coding.md` | 任何编码任务开工前 |
| `docs/dev-standards/api-contract.md` | 涉及接口、数据格式、错误码的任务 |
| `docs/dev-standards/frontend.md` | 前端任务（框架：Vue/React 待定） |
| `docs/dev-standards/backend-java.md` | 后端 Java 任务 |
| `docs/dev-standards/device-go.md` | 设备端 Go 任务 |
| `docs/dev-standards/git-workflow.md` | 分支、提交、PR、评审 |
| `docs/dev-standards/testing.md` | 写测试、改测试 |
| `docs/dev-standards/security.md` | 涉及鉴权、敏感数据、输入校验 |

## 技术栈现状（2026-08）

- 前端：Vue 或 React（**未定**，规范待定，禁止预设框架假设）
- 后端：Java
- 设备端：Go
- AI 工具：ZCode（团队统一使用，配置见 `ai-coding.md`）
