# Claude Code 软件开发团队

总 Leader 对接用户并建队。每个开发领域由一位 PM 写 PRD、派工和验收，默认一位 Coder 端到端实现并跟进修复，复杂需求按可独立验收的任务增派 Coder，至少一位 QA 独立评审并测试。UI 随交互需求加入。同一 Team 的成员可按名直接通信。

小项目默认一个产品领域，功能按模块组织。Leader 从 `docs/INDEX.md` 管理交付与决策。PM、Coder、QA、UI 分别维护产品文档、开发文档、测试用例和设计稿，统一按验收编号追溯。[文档路径与检查命令](.claude/team/README.md#领域与文档)

## 在项目中启用

使用支持 Agent Teams 的 Claude Code。Windows 与 Linux 都可从项目根目录直接启动。框架额外运行时依赖为零。项目自身的构建、测试环境按项目要求准备。

从本目录试用，或把 `.claude/` 合并到项目根目录。已有配置时合并 [settings.json](.claude/settings.json) 的 env 与 teammateMode，按文件合并 agents、commands 和 team，保留项目自己的设置。

```bash
claude --agent leader
```

在交互终端中直接启动。以具名 PM 回信和成员表为建队依据。模板包含 Linux x64 的 `team` 和 Windows x64 的 `team.exe`，可以只保留对应平台的文件。其他架构或无法执行程序时，Leader 按[团队手册](.claude/team/README.md#启动与交接检查)使用 Claude Code 内置工具进行登记、检查和交接。

### 已有项目

在上面的 Claude 会话里运行 [初始化命令](.claude/commands/init-domains.md)。以下三种调用任选一种。

| 调用 | 作用 |
| --- | --- |
| `/init-domains` | 盘点整个项目，登记有证据的新领域，报告冲突和未覆盖范围 |
| `/init-domains 订单和支付` | 聚焦指定业务流程 |
| `/init-domains 仅盘点` | 只读分析，输出候选领域、依据和待核对点 |

Leader 根据现有代码、依赖、数据写入、接口和测试识别业务规则。已有代码且尚无登记时，直接提出开发需求也会触发相关范围的初始化。登记时自动更新 `docs/INDEX.md` 的目录表。每个领域在 `docs/domains/<id>/domain.json` 中登记，README 保存领域记忆；相同 ID 的已有记录和手写内容在初始化时保留。可随时在项目根目录查看汇总和校验结果。

| 终端 | 查看领域 |
| --- | --- |
| Windows PowerShell 或 cmd | `.\.claude\team\team.exe domains list` |
| Linux | `./.claude/team/team domains list` |

### 新需求

在同一会话中描述目标和验收场景。例如“玩家断线后重试领取奖励，确保每人只入账一次。请用 Agent Teams 实现并验证”。Leader 查找已有领域，必要时登记新的业务或平台领域。PM 接手后拆分任务并申请人员，Leader 根据任务依赖创建队友。UI、Coder、QA 按实际名称协作。PM 保留交接记录，Leader 核验证据并关闭本轮成员。

| 角色 | 类型 | 职责 |
| --- | --- | --- |
| [总 Leader](.claude/agents/leader.md) | leader | 领域识别、总体验收、用户沟通、人员调度 |
| [产品经理](.claude/agents/pm.md) | pm | PRD、任务依赖、跨组承诺和领域交接 |
| [设计师](.claude/agents/ui.md) | ui | 界面、交互状态、设计验收 |
| [Coder](.claude/agents/dev.md) | dev | 架构、前后端、数据和测试代码 |
| [QA](.claude/agents/reviewer.md) | reviewer | 代码审查、独立测试、回归和质量判断 |

项目设置启用进程内队友、消息及任务工具。每位队友有独立上下文，启动时由 Leader 交代角色和任务。文件分工由角色指令和交接约定落实，命令工具的实际写入权限由运行环境决定。涉及源码只读约束时可让 QA 使用只读源码及独立构建目录。团队规模由就绪任务、模型预算和验证能力决定。

维护者可在 [tools](tools/) 使用 Go 1.25+ 标准库离线重建。进入 `tools/` 后运行 `go test ./...`。下列命令在 Linux 交叉编译 x64 版本。

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o ../.claude/team/team .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o ../.claude/team/team.exe .
```

详见[运行手册](.claude/team/README.md)、[软件开发案例](../docs/claude-agent-teams-software-development.md)和 [Claude Code Agent Teams 文档](https://code.claude.com/docs/en/agent-teams)。
