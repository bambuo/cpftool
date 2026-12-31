# 编码规范

本规范适用于本仓库（Go MCP 服务器）。格式细节以 `gofmt` 为准不再赘述；与 [AGENTS.md](../AGENTS.md) 配套，术语见 [glossary.md](glossary.md)。

## 1. 工具链

- Go 1.27+；模块路径 `github.com/bambuo/cpftool`，单层 `package main`，不拆 `internal/`。
- 完成标准：`gofmt -l .` 无输出、`go vet ./...` 通过、`go test ./... -count=1` 全绿。
- 依赖最小化：标准库 + `github.com/modelcontextprotocol/go-sdk`。新增直接依赖需充分理由，并同步 `go.mod`/README。

## 2. 文件组织

- 按职责分文件，一个文件一件事：协议装配 `main.go`、算法 `cpf.go` / `cnpj.go`、共享纯函数 `taxid.go`。
- 算法文件禁止 import `context`、`mcp` 等协议包，保持纯函数（随机数注入除外），可脱离服务器独立单测。
- 测试与被测代码同目录同包（`package main`），文件名 `<主题>_test.go`。

## 3. 命名

- **文件**：小写单词或简短复合词。
- **函数 / 变量**：语义命名，沿用现有风格
  - 校验谓词：`validCPF`、`validCNPJ`（不用 `isValidXxx`，避免与 JSON 字段 `isValid` 混淆）
  - 生成/格式化：`generateCPF`、`formatCPF`、`cpfCheckDigit`
  - 处理函数：`handleGenerateCPF`、`handleValidateCNPJ`；装配 `newServer`；小工具 `boolPtr`
  - 常量：`maxBatch`；表：`cpfUFRegion`、`ufCodes`、`cnpjWeights1/2`
- **结构体**：`generateCPFInput/Output`、`generateCNPJInput/Output`、`validateInput/validateOutput`、`validateResult`、`validateSummary`。
- **JSON 字段**：lowerCamelCase，现有字段名为契约固定值：`count`、`format`、`states`、`values`、`cpfs`、`cnpjs`、`summary`、`results`、`value`、`isValid`、`total`、`valid`、`invalid`。改名即破坏兼容，必须同步 README 与测试。
- **MCP 工具名**：snake_case 动词短语（`generate_cpf`、`validate_cpf`、`generate_cnpj`、`validate_cnpj`）；`Title` 用 PascalCase（如 `Generate CPF`）。
- **错误文案**：英文、小写开头、句末无标点、包含具体约束与实测值。

## 4. 输入/输出结构体与 Schema

- 可选项用指针字段 + `omitempty`（如 `*int`、`*bool`），缺省值在 handler 内落地；必填项不加 `omitempty`。
- 每个字段必须写 `jsonschema` 描述（英文短语，说明范围、默认值与格式示例）；它是字段说明的唯一来源，不要另写行内注释重复描述。
- Schema 完全由 SDK 从结构体推断：禁止手工设置 `InputSchema` / `OutputSchema`，禁止手工填充 `CallToolResult.StructuredContent`。handler 结果参数恒返回 `nil`，由 Output 值生成 `Content` 与结构化结果。
- 输出结构保持稳定类型：`count` + 字符串切片，或 `summary` + `results`；不要出现一字段多类型。

## 5. 参数校验与错误处理

- 可纠正的用户输入问题一律通过返回 `error` 表达（SDK 转为 `IsError=true` 的工具错误）；不得 panic，不得返回协议级错误。
- 错误文案示例：`count must be between 1 and 100`、`at most 100 values are allowed per call (got 101)`、`invalid state "XX": use a two-letter UF code (...)`。
- 校验顺序：数量范围（1–100）→ 枚举合法性（UF 忽略大小写并 Trim）→ `values` 拆分 → 空/超限检查。
- `values` 拆分规则（`splitValues`）：按逗号、分号、换行、回车切分；逐项 `TrimSpace`；丢弃空项；拆分后总数必须为 1–100。
- 除 `randIntN` 中不可达的随机源错误外，禁止使用 panic。

## 6. MCP 工具注册约定

- 统一使用 `mcp.AddTool` + 泛型 `ToolHandlerFor[In, Out]`；In/Out 用具体结构体而非 `any`，以获得自动 schema 校验与结构化输出。
- 工具描述：英文完整句（首字母大写、句号结尾），必须写清数量上限（1–100）、输出格式示例、算法依据（Receita Federal check-digit）。
- 注解矩阵（`OpenWorldHint`/`DestructiveHint` 为 `*bool`，nil 默认 true，必须用 `boolPtr(false)` 显式给值）：

| 工具 | ReadOnlyHint | IdempotentHint | OpenWorldHint | DestructiveHint |
| --- | --- | --- | --- | --- |
| `generate_cpf` / `generate_cnpj` | true | false | false | false |
| `validate_cpf` / `validate_cnpj` | true | true | false | false |

- 生成类工具不对环境产生副作用，故 `ReadOnlyHint=true`；因输出随机，`IdempotentHint=false`。
- stdout 专用于 JSON-RPC 帧：禁止 `fmt.Println` 等一切写 stdout 的输出；日志与致命错误只走 `log`（默认 stderr）。

## 7. 算法实现

- 纯函数、无全局可变状态；权重表、财政区域表为包级变量并附用途注释。
- 随机数只用 `crypto/rand`（经 `randIntN`），禁用 `math/rand`。
- 生成器不变量：返回值必须通过对应校验函数；遇到全同数字必须重抽（`for` 循环）。
- 解析统一先 `digitsOnly`；校验前检查长度与全同数字。
- 格式化函数（`formatCPF` / `formatCNPJ`）：数字长度精确匹配（11 / 14）才格式化，否则原样返回。
- 校验回显（`normalizeForDisplay`）：`format=true` 且长度匹配 → 格式化；否则有数字 → 纯数字；否则 → Trim 后原文。
- `cpfUFRegion` 与 `ufCodes` 必须同步维护同一组 27 个 UF，任一处新增/删除都要同时改另一处并补测试。

## 8. 测试规范

- 每个算法函数配单元测试；改动算法必须留下可复现的基准用例。
- **基准值来源**：新的基准号码必须经 cpfgenerator.org 官方 API（`POST /api/cpf/validator`、`/api/cnpj/validator`）实测确认后再写入测试，不得凭记忆或随意构造。
- 性质测试：循环 300 次生成，断言合法性与格式正则；财政区域测试遍历全部 27 个 UF（每 UF × 10 次）。
- 禁止断言随机生成的完整号码字面值或唯一性。
- 每个 MCP 工具必须有端到端测试：`server_test.go` 通过 `go build` 产出临时二进制 + `mcp.CommandTransport` 走真实 stdio JSON-RPC；覆盖正常分支与可纠正错误分支（`expectToolError`）。
- 错误断言用 `strings.Contains` 匹配关键约束片段，不锁死整句。
- 复用现有测试助手：`connectSession`（带 30s 超时与自动关闭）、`callTool`、`decodeStructured[T]`、`expectToolError`。
- 测试内禁止访问网络；外部基准以硬编码常量固化。

## 9. 注释与文档

- 代码注释用英文、默认不写；只解释非显而易见的约束、算法出处或表含义（如财政区域、生成器重抽），单行说明，不写多段注释块。
- 仓库文档用中文。四份文档职责固定：
  - `README.md`：面向使用者——功能、参数、返回、构建、MCP 客户端配置
  - `AGENTS.md`：面向协作者——命令、文件地图、修改指南、红线
  - `docs/glossary.md`：领域 / 协议 / 测试术语
  - `docs/coding-standards.md`：本规范
- 改参数、返回值或限制时同步链条：结构体 → 测试断言 → README →（涉及新术语时）术语表。

## 10. 安全与合规

- 仅用于生成测试/开发用虚构号码；文档与工具描述不得暗示其为真实证件。
- 运行时不发起网络请求、不存储输入、不引入 PII 收集。
- 工具输出会原样回显校验输入（含规范化形式），这是预期行为，不得在日志中额外记录用户输入。
