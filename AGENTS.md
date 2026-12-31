# AGENTS.md

本仓库是巴西 CPF / CNPJ 生成与校验的 MCP 服务器（Go，stdio 传输），功能对应 [cpfgenerator.org](https://cpfgenerator.org/zh)。
本文档面向在本仓库工作的 AI 与人类协作者；配套文档：[README.md](README.md)（使用者视角）、[docs/glossary.md](docs/glossary.md)（术语表）、[docs/coding-standards.md](docs/coding-standards.md)（编码规范）。

## 快速命令

| 目的 | 命令 |
| --- | --- |
| 构建（产出 `cpftool-mcp`） | `go build -o cpftool-mcp .` |
| 全量测试（禁缓存） | `go test ./... -count=1` |
| 静态检查 | `go vet ./...` |
| 格式检查（应无输出） | `gofmt -l .` |
| 本地运行（stdio 等待 JSON-RPC） | `./cpftool-mcp` 或 `go run .` |

Go 1.27+，模块 `github.com/bambuo/cpftool`，唯一直接依赖 `github.com/modelcontextprotocol/go-sdk`。

## 文件地图

| 路径 | 职责 |
| --- | --- |
| `main.go` | MCP 服务端装配：`newServer` 注册 4 个工具；输入/输出结构体（JSON Schema 由 SDK 推断）；处理函数与参数校验；`main` 启动 `StdioTransport` |
| `cpf.go` | CPF 算法：财政区域表 `cpfUFRegion`、UF 列表 `ufCodes`、`cpfCheckDigit`、`validCPF`、`generateCPF`、`formatCPF` |
| `cnpj.go` | CNPJ 算法：权重表 `cnpjWeights1/2`、`cnpjCheckDigit`、`validCNPJ`、`generateCNPJ`、`formatCNPJ` |
| `taxid.go` | 共享纯函数：`digitsOnly`、`allSameDigit`、`toInts`、`randIntN`（crypto/rand） |
| `cpf_test.go` / `cnpj_test.go` | 算法单元测试：基准用例（golden）+ 性质循环（300 次）+ 全 27 个 UF 区域位检查 |
| `server_test.go` | 端到端 MCP 测试：构建真实二进制经 stdio 走完整 JSON-RPC 协议 |
| `README.md` | 面向使用者的工具说明与客户端配置 |
| `docs/glossary.md` | 领域与协议术语表 |
| `docs/coding-standards.md` | 编码规范（强制约定） |

## 核心流程

`tools/call` → SDK 按 Input 结构体校验并反序列化 → handler（参数校验 + 调用算法）→ 返回 Output 结构体，SDK 自动填充 `StructuredContent` 并生成文本 `Content`（JSON）。handler 返回 `error` 时 SDK 生成 `IsError=true` 的工具错误结果，而不是协议错误。

4 个工具：`generate_cpf`、`validate_cpf`、`generate_cnpj`、`validate_cnpj`。参数与返回见 [README.md](README.md)。

## 修改指南

- **新增工具**：在 `main.go` 定义 `xxxInput`/`xxxOutput` 结构体与 `handleXxx` → 在 `newServer` 中 `mcp.AddTool` 注册（写 `jsonschema` 字段描述与 `ToolAnnotations`）→ 在 `server_test.go` 补端到端用例（正常分支 + 可纠正错误分支）→ 同步 README 工具表。
- **改动算法或常量**：同步 `cpf_test.go` / `cnpj_test.go` 的基准用例与性质测试；新增基准值必须先经 cpfgenerator.org 官方 API 实测确认（见编码规范第 8 节）。
- **改动 UF / 财政区域**：`cpfUFRegion` 与 `ufCodes` 必须保持同一组 27 个 UF；同步 README 的区域映射表。
- **新增领域术语或协议术语**：同步 `docs/glossary.md`。
- **改动参数、返回值、限制**：按 结构体 → README → 测试断言 → 术语表（如涉及）的顺序全链路同步。

## 不变量（红线）

1. 生成结果必须 100% 通过 `validCPF` / `validCNPJ`；随机数只用 `randIntN`（crypto/rand），禁用 `math/rand`。
2. 单次调用上限 `maxBatch = 100`：`count` 1–100；`values` 拆分后 1–100。
3. stdout 专用于 JSON-RPC 协议帧；禁止任何写 stdout 的打印（`fmt.Println` 等），日志与致命错误只能走 `log`（stderr）。
4. 工具描述用英文完整句（首字母大写、句号结尾）；面向用户的错误信息用英文、小写开头、句末无标点；仓库文档用中文。
5. 测试不得访问网络；外部基准值以硬编码常量固化。
6. 测试不得断言随机输出的完整字面值，只断言性质（合法性、格式、区域位）。
7. 不手工覆盖 InputSchema/OutputSchema，不手工填充 `CallToolResult`（首个返回值恒为 `nil`，靠 Output 值生成结构化结果）。
8. `gofmt -l .` 无输出、`go vet ./...` 通过、`go test ./... -count=1` 全绿，才算完成。
