# 术语表

本仓库涉及的巴西税务号码领域术语、MCP 协议与实现术语，以及测试术语。三列：术语、含义、对应实现/位置。

## 1. 巴西税务号码（领域术语）

| 术语 | 含义 | 对应位置 |
| --- | --- | --- |
| **CPF**（Cadastro de Pessoas Físicas） | 巴西个人纳税人登记号，11 位数字，相当于个人身份证/税号，用于银行开户、报税、购物等 | `cpf.go` |
| **CNPJ**（Cadastro Nacional da Pessoa Jurídica） | 巴西法人登记号，14 位数字，相当于企业营业执照注册号/税号 | `cnpj.go` |
| **Receita Federal** | 巴西联邦税务局，CPF/CNPJ 校验算法的制定方 | 工具描述中的算法依据 |
| **UF**（Unidade Federativa） | 巴西联邦单位代码：26 个州 + 联邦区 DF，共 27 个；本仓库用两字母代码（`SP`、`RJ`、`DF`…） | `cpfUFRegion`、`ufCodes` |
| **财政区域 / Fiscal region** | 由 CPF 第 9 位（基础码最后一位）编码的纳税登记地区，数字 0–9 对应 UF 分组 | `cpfUFRegion`（映射表见 README） |
| **基础码 / Base digits** | 不含校验位的部分：CPF 前 9 位、CNPJ 前 12 位 | `generateCPF`、`generateCNPJ` |
| **校验位 / Check digit**（dígito verificador） | 末尾 2 位，由加权求和模 11 推导；CPF 权重递减（10..2 / 11..2），CNPJ 权重 5..2,9..2（首）/ 6..2,9..2（次） | `cpfCheckDigit`、`cnpjCheckDigit` |
| **全同数字 / All-same digits** | 形如 `11111111111`、`00000000000000` 的号码，任何情况下都判为无效 | `allSameDigit` |
| **格式化 / Formatted** | CPF `XXX.XXX.XXX-XX`；CNPJ `XX.XXX.XXX/XXXX-XX` | `formatCPF`、`formatCNPJ` |
| **原始 / Raw** | 不含标点的纯数字形式（11 / 14 位） | `format=false` 分支 |
| **规范化 / Normalization** | 校验前用 `digitsOnly` 去掉所有非数字字符，从而同时接受格式化和原始输入 | `digitsOnly` |
| **批量 / Batch** | 单次工具调用可处理的号码数量上限，固定 100 | `maxBatch` |

### 易混淆点

- **第 9 位的下标**：在 11 位原始数字中是下标 8；在格式化字符串 `XXX.XXX.XXX-XX` 中是下标 10（见 `server_test.go` 的区域位断言）。
- **`format` 参数语义**：生成工具控制输出形态（格式化/原始）；校验工具控制回显形态——`true` 时长度匹配的号码统一格式化为规范形式，`false` 时只回纯数字。
- **校验回显规则**（`normalizeForDisplay`）：`format=true` 且数字长度匹配 → 格式化；否则有数字 → 纯数字；否则 → Trim 后的原文。无效号码同样会被规范化显示，有效性由 `isValid` 单独给出。
- **站点与本地**：网站“州份”下拉框在前端代码中未接入生成逻辑；本工具将 `states` 正确接入第 9 位财政区域，属对站点功能的补全。

## 2. MCP 协议与实现术语

| 术语 | 含义 | 对应位置 |
| --- | --- | --- |
| **MCP**（Model Context Protocol） | 面向 LLM 工具调用的开放协议，基于 JSON-RPC 2.0 | `github.com/modelcontextprotocol/go-sdk/mcp` |
| **stdio transport** | 用 stdin/stdout 传输换行分隔 JSON-RPC 帧的传输方式，本服务器唯一运行模式 | `mcp.StdioTransport`（`main.go`） |
| **Tool / 工具** | 服务器暴露的可调用能力，含 `name`、`title`、`description`、`inputSchema`、`outputSchema`、`annotations` | `newServer` 中 4 个 `mcp.AddTool` |
| **Input / Output Schema** | 由 SDK 从 Go 结构体推断的 JSON Schema 2020-12；字段描述来自 `jsonschema` struct tag | `generateCPFInput` 等结构体 |
| **`jsonschema` tag** | 结构体字段上的描述标签，是字段说明的唯一来源（不是注释） | `main.go` |
| **StructuredContent** | SEP-2106 定义的结构化结果字段；SDK 自动填入 Output 值，并同时生成 JSON 文本 `Content` | `validateOutput` 等 |
| **Tool error（`IsError`）** | 工具级错误：`CallToolResult.IsError=true`，由 handler 返回 `error` 触发；LLM 可见并自纠 | `handleValidateCPF` 等返回的 `error` |
| **Protocol error** | JSON-RPC 层错误（如未知工具、参数 schema 不合法），与 Tool error 严格区分 | SDK 处理，业务代码不直接产生 |
| **ToolAnnotations** | 工具行为提示：`readOnlyHint`、`idempotentHint`、`openWorldHint`、`destructiveHint` | `mcp.ToolAnnotations` |
| **`ToolHandlerFor[In, Out]`** | SDK 泛型处理函数签名 `func(ctx, *CallToolRequest, In) (*CallToolResult, Out, error)` | `handleGenerateCPF` 等 |
| **`CommandTransport`** | 测试用传输：把真实二进制作为子进程经 stdio 连接，模拟真实客户端 | `server_test.go` |
| **生命周期方法** | `initialize` → `notifications/initialized` → `tools/list` / `tools/call` | SDK 自动握手 |

## 3. 测试术语

| 术语 | 含义 | 对应位置 |
| --- | --- | --- |
| **基准值 / Golden value** | 经 cpfgenerator.org 官方 API 实测确认后固化的号码样本 | `TestValidCPF`、`TestValidCNPJ` 表 |
| **表驱动测试 / Table-driven test** | 用用例表逐项断言（输入 → 期望） | `TestValidCPF`、`TestValidCNPJ` |
| **性质测试 / Property test** | 批量随机生成后只断言性质：合法性、格式正则、财政区域位，不断言具体值 | `TestGenerateCPF`、`TestGenerateCNPJ` |
| **端到端（e2e）测试** | 构建真实二进制，经 stdio 走完整 MCP 协议（`tools/list`、`tools/call`、错误分支） | `server_test.go` |
| **工具错误断言** | 验证 `IsError=true` 且文案包含关键约束片段，不锁全文 | `expectToolError` |
