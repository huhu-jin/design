# 团队运行约定

从项目根目录运行。Leader 对接用户、建队和登记领域，PM 管理本域任务与交接，UI 负责交互文档，dev 负责架构与所有代码，reviewer 独立审查和测试。实例名采用 `<领域>-pm`、`<领域>-ui-1`、`<领域>-coder-1`、`<领域>-qa-1`，以总 Leader 给出的实际名称寻址。每个领域共享一份长期记录。

## 启动与交接检查

在含 `.claude/` 的项目根目录直接运行 `claude --agent leader`，使用交互式终端和项目默认的进程内队友。启动后先确认具名 PM 在本 Team，第一条回信到达 Leader，再按回信派发。普通异步代理缺少团队身份时，保留工作树与交接记录，结束旧实例后在交互终端重启并复用已登记领域。

本手册以下示例按 Linux 写。Windows PowerShell 和 cmd 将 `./.claude/team/team` 换成 `.\.claude\team\team.exe`，其余参数一致。Windows 的 Git Bash 使用 `./.claude/team/team.exe`。包含空格的值和文件路径使用双引号。Linux 复制后丢失执行位时可运行 `chmod +x .claude/team/team`。领域根目录取自程序所在的 `.claude/team/`。从项目根运行可使输入输出相对路径一致。

**仅使用 Claude Code 内置工具时**，Leader 按以下流程操作，并记录实际核对方式。

- 用 Glob、Read、Grep 查找入口和 `docs/domains/*/domain.json`。只读盘点只汇报。登记前核对 ID、唯一资产、有效前置和依赖环。Leader 独写领域登记和索引，在 `<!-- agent-team:domains:start -->` 与 `<!-- agent-team:domains:end -->` 之间维护目录表。新建记录参考下方清单，补齐 `kind`（默认 `business`）、`status`（默认 `active`）、`owns`、`provides`、`depends_on`（默认空数组）。保留原 README，缺失时创建交接骨架。
- 用 TaskList、TaskGet、成员回信确认实际负责人、状态和完整前置关系。用 Write 将派工及交接记录分别写到未占用的新路径，按 `team`、`leader`、`members`、`acceptance_id`、`tasks`、`captured_at`、`issues` 保存 JSON。tasks 为以任务号字符串为键的对象，每项含 `subject`、`owner`、`status`、`blockedBy`。共享表不可用时引用 PM 清单，注明证据来源。
- 总验收完成前，逐项核对责任文档、有效链接和实际证据，确认其他任务完成、覆盖所有依赖，并记录负责人变更。完成后若已清表，记录最后可见状态和回执。自动监测需要下方的独立程序。

从当前会话的 Agent 返回值取团队名，核对当前 Leader 和成员。只查询本次团队，避免枚举环境变量和其他会话。共享表可能在最后一项完成后清空。分工就绪就保存派工快照。总验收是 Leader 的独立任务，依赖 PM 的交接。前置完成后将总验收置为 `in_progress`，核对交接和索引，保存第二份快照再完成总验收。以下示例使用总验收任务号 4，按本轮替换团队名、任务号和文件路径。

```bash
./.claude/team/team check session-12345678 --plan-acceptance 4 --snapshot docs/plan-12345678.json
./.claude/team/team check session-12345678 --baseline docs/plan-12345678.json --acceptance 4 --snapshot docs/handoff-12345678.json
```

`--plan-acceptance` 要求总验收由 Leader 持有且为 pending。`--acceptance` 要求总验收正在执行，其他任务均已完成。两者都会沿 blockedBy 逐层核对，报告遗漏的任务。多领域项目把每个 PM 的交接接到同一总验收。`--baseline` 核对派工快照问题、消失的任务与已登记的总验收号。异常快照用于排查，修正后用新文件名重采。主动缩减范围时由 PM 记录撤销事项与原因，核对差异后另存新的派工快照。若表已清空，沿用之前的快照，结合 PM 的任务记录、QA 结论和实际产物复核，标明缺失项。

返修按实际退回创建。例：实现 #2 已交付，QA #3 退回。PM 将 #3 恢复 pending，新建修复 #5 依赖 #2，给 #3 追加前置 #5。开发提交新版后原 QA 复验。UI 实装核对同理，PM 交接等待两项结果。

命令输出的「前置已满足」列出负责人已登记且图中前置均完成的 pending 任务。PM 核对所需版本、外部证据及成员回执，向尚未接手的负责人发一次定向消息。等待新证据时让出本轮。

有交互的交付需记录一次从正式入口出发的实测。例：浏览器打开交付页面，按下并松开方向键，确认角色移动后停止、计数更新、控制台无异常。QA 在对应版本核对证据，注明亲测或外部实测。先核对输入到业务结果的完整路径，再验收截图。

工具按 Claude Code 2.1.358 的本地布局，从 `CLAUDE_CONFIG_DIR`（Linux 默认 `~/.claude`，Windows 默认 `%USERPROFILE%\.claude`）只读指定团队的 `teams/<team>/config.json` 和 `tasks/<team>/*.json`。检查空表、无效 owner、状态、缺失前置、依赖环和提前启动。`--complete` 还要求所有任务已完成。快照保留成员名、任务号、标题、负责人、状态、前置、检查结果和 UTC 时间。指定新的文件名，已有文件会受保护。问题返回非零，已有任务的异常快照可供复盘。任务正在变更时，等负责成员回报后复查。版本或存储布局不同、文件无法读取时，用 TaskList 和 TaskGet 核对并由 PM 保存交接记录。

如需留存总验收完成的时刻，可在派工快照通过后，从另一个终端或后台运行一次以下命令。示例最多监测 1800 秒。主会话继续开发，按上述流程先保存交接快照再完成总验收。

```bash
./.claude/team/team check session-12345678 --baseline docs/plan-12345678.json --wait-complete 1800 --snapshot docs/final-12345678.json
```

监测每 0.5 秒读取一次本团队的任务表。所有任务完成且总验收覆盖全部任务时写出最终快照并退出。超时、漏项、任务消失或表已清空会报告失败。采样可能错过短暂状态，保留派工与交接快照作为核对依据。监测进程只读团队文件，成员不需要自行轮询。

等待前置的任务保留 `pending`，需要并行的设计和验收执行分开派发。验收结论以实际版本、命令、用例和独立 QA 报告为准。暂停或改变范围时，先通知相关人员停止写入，使用不带 `--complete` 的快照，PM 在交接记录中补充中止原因、证据与恢复条件，再回收。收到关闭应答后检查成员表和最后写入，记录迟到的产物。重启时按快照和文件差异重建待办，以新会话实际任务号更新依赖。

## 任务换人

1. Leader 通知原写者停止编辑和任务更新。PM 暂停该版本的验收。接任者可先只读了解情况。
2. 收到停写回执或确认原实例退出后，PM 核对最后落盘的文件，在交接记录中保存任务号、原负责人、新负责人、停写时间、版本和待复验项。
3. PM 更新同一任务的 owner 和 pending 状态，通知新负责人复读 TaskGet 后接手。接任者先核对版本差异再写入。原写者延迟完成的消息由 PM 核实，涉及旧版的测试需重跑。
4. 验收前用 `--baseline` 对照派工记录。命令提示「核对交接」，并在新快照的 `owner_changes` 中记录负责人变化。该字段比对两个时点，实际编辑者及操作先后需另核工具回执。已完成任务的原作者需要退出时，先保存带成员信息的快照和交接证据。

## 领域与文档

小项目默认一个产品领域、一位 PM。将页面、用例、数据源、任务编排、公共组件和表登记为模块或资产。只有业务长期独立排期、责任清晰且可以独立发布验收，才拆成另一个领域。已有领域过细时先汇总资产、入口、依赖与证据，保留历史记录，核对引用后再合并。

总 Leader 维护 `docs/INDEX.md`。在表格外记录目标、关键决策与原因、负责人、模块边界、版本和遗留事项。各角色在 `docs/domains/<id>/` 下按验收编号更新自己的章节，每份文档同时只有一位写者。每次都从索引和上次交接读起。

| 责任人 | 文件 | 交付要求 |
| --- | --- | --- |
| PM | `PRD.md` | 用户、目标、范围、成功与失败场景、验收编号和变更依据 |
| Coder | `DEVELOPMENT.md` | 代码路径、关键逻辑、接口与错误、表字段和类型、主外键、索引、事务及迁移回滚。无持久化时注明数据来源与影响 |
| QA | `TEST_CASES.md` | 关联验收编号的前置条件、输入、步骤、预期、实际结果、测试定位、版本和缺陷复测 |
| UI | `ui/design.md` | 涉及界面时记录布局、交互、异常状态、适配及实装核对，附证据和差异处理 |
| PM | `README.md` | 本轮交接、决定与依据、验收版本、未决事项与下一步负责人 |

登记发生变化时工具自动刷新索引表。文档完成后，Leader 运行 `./.claude/team/team domains index`，再运行 `./.claude/team/team domains index --check`。涉及 UI 时两条命令都加 `--with-ui <id>`，多域可重复该参数。检查覆盖在用领域的文件存在性、空文件、原样保留的 README 交接骨架和索引同步。Leader 还要打开相应章节核对内容和证据。人工内容写在自动表格标记之外。

## 现有项目接入

用户运行 `/init-domains` 或直接要求初始化时，执行 Leader 的接管流程。`/init-domains 仅盘点` 只读分析，`/init-domains 订单和支付` 只处理指定范围。先用 `./.claude/team/team domains init` 查看已有登记和项目入口。该命令只列文件线索，Leader 结合源代码、业务文档、数据写入、调用方和测试确定边界。单仓多服务要核对共用模块；同一业务的 controller、service、repository 和前端属于一条交付链。范围外的未知依赖记为待核对项。

Leader 用 Write 将实际证据整理为 UTF-8 JSON 数组，保存到本次独占的清单文件，例如 `docs/domains-plan.json`。示例路径需替换成项目内真实文件。

```json
[
  {
    "id": "shop", "name": "商城", "scope": "选购商品与下单",
    "owns": ["table:orders", "table:products"], "provides": ["create_order"],
    "evidence": ["src/orders.js", "tests/orders.test.js", "src/catalog.js"]
  }
]
```

运行 `./.claude/team/team domains init --apply docs/domains-plan.json`。支持标准输入的终端也可用 `init --apply -`。ID 用小写英文、数字和连字符，以字母开头。`evidence` 是项目根目录下现有文件的相对路径。`owns` 用稳定的唯一资产名，例如 `table:orders`、`component:date-picker`。`depends_on` 只填交付所需的直接前置领域，双向运行时调用写到领域 README。导入先校验全部新条目，再按依赖顺序写入。遇到中断，复查 list 后重跑同一清单。已有 ID 包括归档领域都跳过，变更职责要显式 update。

## 日常维护

每个 `docs/domains/<id>/domain.json` 是一条注册记录，`list` 聚合输出并检查重复资产和无效依赖。由总 Leader 执行以下操作。create 适合新需求，首次建域还会生成 README 骨架。已有人工 README 继续由原维护者和 PM 管理。

```bash
./.claude/team/team domains list
./.claude/team/team domains update shop --owns table:orders table:products table:order_items
./.claude/team/team domains archive legacy
./.claude/team/team domains restore legacy
```

update 只替换显式给出的字段，`--owns`、`--provides` 和 `--depends-on` 后提供完整列表，空列表表示清除。拆分或合并前先梳理受影响的调用方，按顺序转移归属、调整依赖、验证后归档。archive 表示业务退役，仍被依赖时先迁移调用方。一般工作结束只关闭实例，保留 active 状态。

## 通信与交接

1. PM 将本次 PRD、验收编号和依赖发给总 Leader。每个开发领域默认一名 Coder 端到端负责同一需求的架构、数据、前后端、验证与修复，另设独立 QA。复杂需求若能按独立验收结果拆分，再为各任务分配 Coder。UI 按新交互需求申请。PM 给出每人的独占范围。Leader 按就绪任务创建队友并回传通讯录。
2. PM 用 TaskCreate 和 TaskUpdate 拆任务、指定唯一负责人和前置任务。TaskGet / TaskList 核对状态。若任一成员缺少 Task 工具，向该成员逐项发消息，由 PM 代记。团队缺少共享任务表时，每位 PM 独写本域 tasks.md，记录任务号、负责人、状态、依赖和证据。
3. 用 SendMessage 分别发给需要行动的人。格式为 `[领域/任务号] 请求或结论 | 版本与证据 | 希望对方做什么`。技术问题直接协商，新增交付由双方 PM 确认任务号与交付点。牵头 PM 向总 Leader 上报冲突和备选方案。
4. 实现和 QA 分开验收。QA 报告 APPROVE、CHANGES_REQUESTED 或 BLOCKED。修复后重新验证。PM 将可复核的证据和未决项写入 README，向 Leader 报告。下次接手要核对交接记录与当前工作树的差异。
