# cpftool-mcp

巴西 CPF / CNPJ 生成与校验 MCP 服务器（Go 实现，stdio 传输）。

仓库：[github.com/bambuo/cpftool](https://github.com/bambuo/cpftool)

## 功能来源

对 [cpfgenerator.org](https://cpfgenerator.org/zh) 的分析与映射：

| 站点功能 | 站点行为 | 对应 MCP 工具 |
| --- | --- | --- |
| CPF 生成器 | 批量生成 1-100 个合法 CPF，支持格式化/原始输出；网页上的“州份”下拉框在前端代码中实际未参与生成 | `generate_cpf`（本工具把 `states` 正确接入第 9 位财政区域） |
| CPF 验证器 | 每行或逗号分隔最多 100 个，返回逐项有效性及统计 | `validate_cpf` |
| CNPJ 生成器 | 批量生成 1-100 个合法 CNPJ，支持格式化/原始输出 | `generate_cnpj` |
| CNPJ 验证器 | 最多 100 个，返回逐项有效性及统计 | `validate_cnpj` |

算法与站点前端/公开 API（`https://cpfgenerator.org/api/...`）一致，本地执行、无网络依赖：

- CPF：9 位基础码 + 2 位校验位（模 11，余数 < 2 取 0），格式 `XXX.XXX.XXX-XX`
- CNPJ：12 位基础码 + 2 位校验位（权重 5..2,9..2 / 6..2,9..2，余数规则同上），格式 `XX.XXX.XXX/XXXX-XX`
- 拒绝全同数字、长度不符等无效值；生成使用 `crypto/rand`

## 工具

### `generate_cpf`

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `count` | integer | 生成数量 1-100，默认 1 |
| `format` | boolean | `true`（默认）输出 `XXX.XXX.XXX-XX`，`false` 输出 11 位原始数字 |
| `states` | string[] | 可选，巴西州代码（UF），限定第 9 位财政区域 |

返回：`{ count, cpfs }`

### `validate_cpf`

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `values` | string[] | 待校验号码，元素内也可用逗号/换行分隔，最多 100 个 |
| `format` | boolean | `true`（默认）输出规范化后的格式化号码，`false` 输出纯数字 |

返回：`{ summary: { total, valid, invalid }, results: [{ value, isValid }] }`

### `generate_cnpj`

参数：`count`（1-100，默认 1）、`format`（默认 `true`）。返回：`{ count, cnpjs }`

### `validate_cnpj`

参数同 `validate_cpf`。返回：`{ summary: { total, valid, invalid }, results: [{ value, isValid }] }`

### 州代码与财政区域（CPF 第 9 位）

| 数字 | 州（UF） |
| --- | --- |
| 0 | AL, CE, MA, PB, PE, PI, RN, SE |
| 1 | SP |
| 2 | RJ |
| 3 | ES |
| 4 | MG |
| 5 | BA |
| 6 | PR, SC |
| 7 | RS |
| 8 | AC, AM, AP, PA, RO, RR |
| 9 | DF, GO, MS, MT, TO |

## 构建与测试

### 安装

```bash
go install github.com/bambuo/cpftool@latest
```

安装后的可执行文件为 `$(go env GOPATH)/bin/cpftool`，将其填入 MCP 客户端配置的 `command` 即可。

### 从源码构建与测试

```bash
go build -o cpftool-mcp .
go test ./...
```

测试包含算法基准用例（来自站点 API 实际响应）以及经由真实 stdio JSON-RPC 的端到端 MCP 测试（`tools/list`、四个工具调用、错误分支）。

## 在 MCP 客户端中配置

```json
{
  "mcpServers": {
    "cpftool": {
      "command": "/absolute/path/to/cpftool-mcp"
    }
  }
}
```

或直接运行：`./cpftool-mcp`（stdio，JSON-RPC 2.0）。
