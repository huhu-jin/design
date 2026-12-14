# Agent Team：Leader + Dev + Reviewer

一个基于 Claude Code Agent Teams 的最小三角色协作团队：

| 角色 | 文件 | 职责 | 权限 |
| --- | --- | --- | --- |
| **Leader** | `.claude/agents/leader.md` | 与用户澄清需求、整体方案设计、拆分任务、决定并派出若干 dev/reviewer、监督评审闭环、最终验收 | 只读 + 任务/消息/派发；不改业务代码 |
| **Dev** | `.claude/agents/dev.md` | 在指定文件范围内实现、验证、按 reviewer 意见修改；代码简练、遵循项目风格 | 读写 + 执行命令，范围受限 |
| **Reviewer** | `.claude/agents/reviewer.md` | 独立审查 dev 代码；先确认正确性，**可读性第一、性能第二**；给出 APPROVE / CHANGES_REQUESTED | 只读（无 Edit/Write） |

## 协作流程

```text
用户 ⇄ Leader
         │ 1. 澄清需求 → 方案设计 → 建任务表（TaskCreate）
         │ 2. 按需派出 1..N 个 dev / 1..N 个 reviewer
         ▼
      dev ──实现/自测──▶ 回报
         ▲                 │
         │ 3. 审查          ▼
      reviewer ◀────── 代码/diff/证据
         │
         │ 4. 阻塞意见 → dev 修改 → reviewer 复审（最多 2–3 轮）
         ▼
      APPROVE → Leader 对照验收标准最终核查 → 向用户汇报
```

## 关键约束

- **文件所有权**：一个文件同一时间只有一个 dev 写入；多 dev 时由 leader 划分互不重叠的范围。
- **Reviewer 只读**：工具白名单没有 Edit/Write，只通过审查意见驱动修改。
- **Leader 不写业务代码**：工具白名单没有 Edit/Write，专注沟通、设计、协调与验收。
- **评审闭环**：`dev 自测 → reviewer 审查 → dev 修复 → reviewer 复审 → APPROVE`；分歧由 leader 基于需求与证据裁决，必要时升级给用户。
- **质量优先级**：正确性是底线，可读性第一，性能第二；不挑剔纯格式问题，不要求无关重构。
- **通信**：共享任务表 + 直接消息，格式 `[任务#id] 状态 | 结论 | 证据 | 需要决策/下一步`；大段结论落盘或进任务描述，消息只发引用。

## 使用方式

1. 将 `.claude/agents/` 与 `.claude/settings.json` 复制到目标项目根目录的 `.claude/` 下（如目标项目已有 settings.json，只需合并 `env.CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`）。
2. 在目标项目根目录启动 Claude Code，并用 leader 作为主会话 agent：

   ```bash
   claude --agent leader
   ```

3. 直接描述需求，例如：“给用户列表加按状态筛选，并补测试。”
   Leader 会先与你确认需求与方案，再建立任务表、派出 dev / reviewer 并监督闭环。

> 说明：Agent Teams 目前为实验特性，需要交互式会话，不支持嵌套团队（每会话一个 team，只有 lead 能派队友）。需要较新版本的 Claude Code。

## 自定义建议

- **模型**：三个定义使用 `model: inherit`。可按团队成本策略调整，例如 leader 用强模型、dev/reviewer 用中等模型。
- **Reviewer 维度拆分**：风险较高时可派多个 reviewer，在 spawn prompt 里分别指定侧重点（如“可读性/结构”与“性能/边界”），避免重叠。
- **项目规范**：在目标项目的 `CLAUDE.md` / `AGENTS.md` 里写清测试命令、分层约束、禁改文件，dev 和 reviewer 会自动加载。
- **轮次控制**：若同一问题修复超过 2–3 轮仍未收敛，leader 应介入裁决或向用户说明取舍。
