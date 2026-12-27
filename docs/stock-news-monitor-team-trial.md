# Claude Code Agent Teams 实测：在存量项目中增加个股分析

2026-12-26，上海时间。目标仓库为 `~/workspace/AI/stock-news-monitor`，团队模板为 `agent-team/.claude/`，Claude Code 版本 2.1.358。开发前工作树已有大量修改和删除，基线在当前工作树上采集。测试使用现有 Python 环境和公开数据接口。

## 操作与观察

| 时间 | 实际动作 | 可核对的产物或结果 |
| --- | --- | --- |
| 19:57 | 合并模板目录，保留原先的项目本地设置。启动 `claude --agent leader --name stock-team-trial --permission-mode acceptEdits --strict-mcp-config --no-chrome`，输入 `/init-domains 全项目`，会话中切换到 auto 模式 | 交互终端运行，团队名为 `session-2642732c` |
| 19:57 | 用 `rtk proxy uv run --frozen python -m pytest -q` 获取基线 | 57 通过，1 失败。原有 `test_workbench_non_trading_day_returns_422` 收到 502 |
| 19:58 | 补充第二步开发目标、候选数据接口、测试要求和人员构成 | 操作者指定 1 位 PM、1 位 UI、2 位开发和 1 位独立 QA，包含 Leader 共 6 个实例 |
| 19:59 | Leader 完成领域清单导入，随后为本次需求新增 stock-analysis | 13 个存量领域和 1 个新增领域。在目标仓库运行 `python3 .claude/team/domains.py list` 查看 |
| 19:59:31 | Leader 派发 stock-analysis-pm | PM 先读代码和资料，首轮详细文档写入失败 |
| 20:03:24 | 观察到 PM 持续准备文档，操作者提醒 Leader 先派工 | 20:03:50 至 20:04:10 依次派出 ui-1、coder-1、coder-2、qa-1，均带 stock-analysis- 前缀 |
| 20:04 | PM 创建 7 项共享任务。前端和 UI 用 SendMessage 向后端确认接口 | 两位开发分别负责服务端和网页，QA 独立审查。任务表是会话内运行状态 |
| 20:05:58 | 操作者将 PM 和 UI 未写成功的文档内容恢复到各自目标路径，通知 Leader | `docs/domains/stock-analysis/PRD.md` 和 `ui/design.md`。这一步需要人工介入 |
| 20:07 | 用临时项目给同一 Leader 增加 Write 和 Edit 后派发 smoke-pm | PM 独立执行 Write、Edit，文件从 draft-PM 变为 tools-PASS。原项目和通用模板同步更新，正在运行的会话继续沿用启动时工具集 |
| 20:08 | QA 对照数据契约检查首版页面，通知前端与 UI 字段不一致 | PM 和后端确认接口以 PRD 为准 |
| 20:13 | 使用无头 Chrome 在页面输入 600519，提交后跳转到 /stock-analysis/600519.SH | 首版实测只命中一条看多规则，看空栏空缺。操作者增加基于同一报告期的下期多空条件，并补充错误交易所校验和回归测试 |
| 20:15 | 根据用户反馈调整分工，PM 把 #4 交给 stock-analysis-coder-1，coder-2 完成交接 | 同一开发实例负责余下集成和 QA 修复。项目配置和通用模板同步修订 |
| 20:19 | 独立 QA 发现中国平安被归入银行。操作者修正“非银行金融”的子串误匹配，增加保险、券商、多元金融和普通租赁样本 | 对贵州茅台、平安银行、中国平安、中信证券、锦波生物实测，均返回企业资料、财报和多空条件 |

## 可复用的改进

- **默认同一功能由同一位 Coder 完成交付。** 本次操作者一开始指定前后端分派，UI、前后端和 PM 需要反复协调字段，QA 发现首版模板与 PRD 不一致。后续同一实例负责取数、计算、API、界面、自测和修复，复杂需求按能够分别上线和验收的任务增派。此次在开发中途合并分工，无法据此量化单人方案的耗时收益。

- **先建立最小协作契约。** 从 PM 启动到 UI 派出相隔 4 分 19 秒。模板改为先发分工短消息、确认写入能力，再补充详细 PRD。共享样例至少覆盖成功、缺失、错误三种数据状态，前端与 QA 从同一样例开始。
- **用真实子任务验证工具。** 单看角色文件会漏掉主会话的工具限制。主会话保留写工具供队友继承，组织指令约束 Leader 只维护组织记录。测试时由具名 PM 写一份最小文档，再让另一位成员实际读取。本次对照验证了 PM 自己创建和编辑文件。
- **把存量工程的边界写进派工说明。** 项目 `.gitignore` 中的 `data/` 也匹配 `src/data/`。这次沿用工作树已有的行情模块，新增实现放在 Git 能识别的源码路径。换机器复现前应确认数据适配层也随项目交付。
- **复核新建领域的理由。** stock-research 已负责涨停个股与全市场估值。stock-analysis 这次独立维护按代码查询的报告和多空情景。若后续始终共用同一批数据规则与维护者，优先把两个入口作为同一领域的模块，减少重复登记。
- **明确验证范围。** 本次验证一个开发领域内的多角色协作，跨领域 PM 承诺、跨主会话通信和百人并发仍需单独试验。

## 交付验证

- 在目标项目执行 `rtk proxy python3 .claude/team/domains.py list`，核对 14 个领域及证据路径。共享任务共 7 项，覆盖产品定义、数据与规则、交互设计、页面接入、独立 QA、UI 复验与交接。
- 在本机以 `rtk proxy .venv/bin/python -m uvicorn src.web.app:app --host 127.0.0.1 --port 18921 --lifespan off` 启动临时验证服务，跳过项目启动期的数据库任务。无头 Chrome 提交 600519，进入 `/stock-analysis/600519.SH`，复核桌面及 390px 窄屏布局。验证地址为本地测试用途。
- JSON 入口 `/api/stock-analysis/{ts_code}`。600519.SZ、300750.SH、510300、000001.SH 返回 400。真实样本覆盖沪深京，均取得 2026 年三季报、公司信息及双向情景。财务指标与条件推演来自公开数据和固定规则。
- 复验 `rtk proxy uv run --frozen python -m pytest -q --disable-warnings --tb=short`，210 项通过，1 项失败。原有非交易日用例已在开发前失败，独立记录。此次试跑包含人工恢复文档、修复分类、市场校验和补齐多空情景，不能作为从头到尾无人介入的样本。
- 专项复验 `rtk proxy uv run --frozen python -m pytest tests/test_stock_profile.py tests/test_stock_analysis_ui.py -q`，153 项通过。QA 提出的行业误判已用真实保险、券商和银行样例复验，情景字段说明和窄屏验证记录分别补入项目 PRD、UI 设计文件。
