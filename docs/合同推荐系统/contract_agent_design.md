# 合同智能检索 Agent 系统设计

## 1. 目标

输入合同原文/扫描件和用户问题，系统能够：

1. 解析合同并生成结构化摘要；
2. 根据问题定位相关合同、章节和条款；
3. 综合摘要与原文证据回答问题；
4. 返回可追溯引用、置信度和必要的风险提示。

建议把“摘要”作为一级检索对象，把“条款分片”作为二级证据对象。摘要负责快速缩小范围，原文条款负责最终作答，避免仅依赖 LLM 生成的摘要导致事实丢失。

## 2. 总体架构

```text
用户/业务系统
      |
      v
API 网关 -> LangGraph Agent 编排
             |
             +-> 问题理解/改写 -> 权限与合同范围过滤
             |                         |
             |                         v
             |                混合检索（BM25 + 向量）
             |                         |
             |                         v
             |                     重排模型
             |                         |
             |                         v
             |              证据校验 -> 回答生成 -> 引用/置信度
             |
             +-> 会话记忆、人工反馈、审计日志

合同上传 -> OCR/解析 -> 清洗分段 -> 摘要抽取 -> embedding -> 索引
```

配套架构图见 [contract_agent_architecture.drawio](./contract_agent_architecture.drawio) 和 [contract_agent_architecture.png](./contract_agent_architecture.png)。

## 3. 核心模块

### 3.1 现有系统边界

当前已有两个外部能力，Agent 不重复实现：

- **专用检索系统**：接收用户问题或改写后的查询，内部完成关键词检索、向量检索和重排序，返回候选合同及匹配分数/摘要片段。
- **业务系统合同 API**：提供合同结构化字段、合同状态、版本、权限和原始合同链接，是合同事实的权威来源。

建议专用检索系统中的每条摘要文档至少带有 `contract_id`、`version`、`is_current` 和 `tenant_id`。Agent 通过 `contract_id` 将检索结果与业务 API 返回的合同对象关联起来。

### 3.2 合同摘要与索引同步

合同摘要由已有入库/索引流水线维护，Agent 只负责查询：

1. 合同创建或版本变更；
2. 生成/更新摘要和 embedding；
3. 将摘要写入专用检索系统；
4. 保证摘要文档与业务 API 中的 `contract_id/version` 一致。

作为过滤或排序条件经常使用的字段（合同类型、行业、状态、主体、金额、到期日）可以同步为检索系统的 metadata；业务 API 仍是这些字段的最终权威。其余字段不必复制。

### 3.3 查询 Agent（LangGraph）

建议使用以下节点：

1. `validate_input`：校验问题、租户和用户身份；
2. `parse_requirements`：提取合同类型、行业、金额、期限、主体、业务场景等条件；
3. `build_search_request`：生成语义查询、关键词查询和硬过滤条件；
4. `call_index_service`：调用专用检索系统，由其完成混合检索和重排序；
5. `call_contract_api`：根据候选 `contract_id` 批量获取结构化字段、权限和合同状态；
6. `post_filter`：剔除无权限、已失效、版本不一致或不满足硬条件的合同；
7. `recommend`：生成 Top-N 合同、匹配分数和推荐理由；
8. `audit`：记录查询、检索请求、候选 ID、过滤原因和最终结果。

### 3.4 专用检索系统接口建议

请求：

```json
{
  "query": "适合互联网公司采购服务器、付款周期不超过30天的合同",
  "filters": {
    "tenant_id": "tenant_001",
    "contract_type": ["采购合同"],
    "industry": ["互联网"],
    "payment_days": {"lte": 30},
    "is_current": true
  },
  "top_k": 20,
  "rerank": true,
  "trace_id": "trace-001"
}
```

返回：

```json
{
  "hits": [
    {
      "contract_id": "c_001",
      "version": 3,
      "score": 0.92,
      "summary_snippet": "服务器采购及运维合同……"
    }
  ],
  "trace_id": "trace-001"
}
```

业务 API 建议提供批量接口，例如 `POST /contracts/batch`，一次传入候选合同 ID，并返回结构化字段、当前版本、状态、权限和原始文件链接。

## 4. 关键数据结构

### 合同摘要 `ContractSummary`

```json
{
  "contract_id": "c_001",
  "version": 3,
  "parties": [{"name": "甲方", "role": "buyer"}, {"name": "乙方", "role": "supplier"}],
  "effective_date": "2026-01-01",
  "expiry_date": "2026-12-31",
  "amount": {"value": 1000000, "currency": "CNY", "tax_included": true},
  "obligations": [{"party": "乙方", "action": "交付", "deadline": "按里程碑"}],
  "termination_conditions": ["重大违约未在30日内补救"],
  "risk_flags": [{"type": "payment", "level": "medium", "evidence_chunk_ids": ["ch_18"]}],
  "summary_text": "...",
  "source_hash": "..."
}
```

### 检索证据 `Evidence`

```json
{
  "contract_id": "c_001",
  "chunk_id": "ch_18",
  "section_path": "第八条 违约责任",
  "page_no": 7,
  "text": "...",
  "score": 0.91,
  "source": "clause"
}
```

## 5. 推荐策略与安全边界

- 检索系统负责相关性排序；Agent 负责条件解析、业务过滤和结果解释。
- 业务 API 返回的字段优先级高于摘要中的同名字段。
- 如果检索结果只有分片级文档，Agent 必须按 `contract_id` 去重并聚合，不能把同一合同重复推荐。
- 对金额、日期、合同状态等硬条件，优先在检索阶段过滤；如果检索系统不支持，必须扩大召回后再调用业务 API 过滤。
- 无权限、已过期、非当前版本的合同不得出现在推荐结果中。
- 推荐理由只能引用检索摘要和业务 API 字段，禁止模型自行编造合同属性。
- 条款检索暂不作为主链路；只有用户进一步询问“为什么推荐”或具体条款时，再按 `contract_id` 触发条款检索。

## 6. MVP 落地顺序

1. 对齐专用检索系统的查询和结果接口；
2. 对齐业务合同 API 的批量查询、权限和版本字段；
3. 实现 LangGraph 流程：问题解析 → 检索 → API 补全 → 过滤 → 推荐；
4. 增加合同去重、失效版本过滤、推荐理由和审计日志；
5. 用标注问题集评测 Recall@K、推荐准确率和越权率。

## 7. 验收指标

- 检索：Recall@10、MRR、nDCG；
- 回答：引用正确率、事实准确率、拒答准确率；
- 工程：P95 延迟、单问 token 成本、索引失败率；
- 安全：越权召回率必须为 0。
