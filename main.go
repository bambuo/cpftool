package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxBatch = 100

type generateCPFInput struct {
	Count  *int     `json:"count,omitempty" jsonschema:"number of CPFs to generate, 1-100 (default 1)"`
	Format *bool    `json:"format,omitempty" jsonschema:"true (default) returns XXX.XXX.XXX-XX; false returns 11 raw digits"`
	States []string `json:"states,omitempty" jsonschema:"optional two-letter Brazilian UF codes (e.g. SP, RJ, RS) restricting the fiscal region digit"`
}

type generateCPFOutput struct {
	Count int      `json:"count"`
	CPFs  []string `json:"cpfs"`
}

type generateCNPJInput struct {
	Count  *int  `json:"count,omitempty" jsonschema:"number of CNPJs to generate, 1-100 (default 1)"`
	Format *bool `json:"format,omitempty" jsonschema:"true (default) returns XX.XXX.XXX/XXXX-XX; false returns 14 raw digits"`
}

type generateCNPJOutput struct {
	Count int      `json:"count"`
	CNPJs []string `json:"cnpjs"`
}

type validateInput struct {
	Values []string `json:"values" jsonschema:"CPF/CNPJ numbers to validate; entries may be comma- or newline-separated (max 100 values)"`
	Format *bool    `json:"format,omitempty" jsonschema:"true (default) returns normalized formatted values; false returns raw digits"`
}

type validateResult struct {
	Value   string `json:"value"`
	IsValid bool   `json:"isValid"`
}

type validateSummary struct {
	Total   int `json:"total"`
	Valid   int `json:"valid"`
	Invalid int `json:"invalid"`
}

type validateOutput struct {
	Summary validateSummary  `json:"summary"`
	Results []validateResult `json:"results"`
}

func boolPtr(b bool) *bool { return &b }

func newServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "cpftool", Title: "CPF/CNPJ Tool", Version: "1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "generate_cpf",
		Title: "Generate CPF",
		Description: "Generate random valid Brazilian CPF numbers (Cadastro de Pessoas Físicas, 11 digits) for testing and development, " +
			"following the Receita Federal check-digit algorithm. Accepts 1-100 numbers per call, formatted (XXX.XXX.XXX-XX) or raw, " +
			"and an optional state (UF) restriction on the ninth digit (fiscal region).",
		Annotations: &mcp.ToolAnnotations{
			Title: "Generate CPF", ReadOnlyHint: true, IdempotentHint: false,
			DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false),
		},
	}, handleGenerateCPF)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "validate_cpf",
		Title: "Validate CPF",
		Description: "Validate Brazilian CPF numbers (11 digits, formatted XXX.XXX.XXX-XX or raw) against the Receita Federal check-digit algorithm. " +
			"Accepts up to 100 values and returns per-value validity plus a summary with total, valid and invalid counts.",
		Annotations: &mcp.ToolAnnotations{
			Title: "Validate CPF", ReadOnlyHint: true, IdempotentHint: true,
			DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false),
		},
	}, handleValidateCPF)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "generate_cnpj",
		Title: "Generate CNPJ",
		Description: "Generate random valid Brazilian CNPJ numbers (Cadastro Nacional da Pessoa Jurídica, 14 digits) for testing and development, " +
			"following the Receita Federal check-digit algorithm. Accepts 1-100 numbers per call, formatted (XX.XXX.XXX/XXXX-XX) or raw.",
		Annotations: &mcp.ToolAnnotations{
			Title: "Generate CNPJ", ReadOnlyHint: true, IdempotentHint: false,
			DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false),
		},
	}, handleGenerateCNPJ)

	mcp.AddTool(server, &mcp.Tool{
		Name:  "validate_cnpj",
		Title: "Validate CNPJ",
		Description: "Validate Brazilian CNPJ numbers (14 digits, formatted XX.XXX.XXX/XXXX-XX or raw) against the Receita Federal check-digit algorithm. " +
			"Accepts up to 100 values and returns per-value validity plus a summary with total, valid and invalid counts.",
		Annotations: &mcp.ToolAnnotations{
			Title: "Validate CNPJ", ReadOnlyHint: true, IdempotentHint: true,
			DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false),
		},
	}, handleValidateCNPJ)

	return server
}

func handleGenerateCPF(_ context.Context, _ *mcp.CallToolRequest, in generateCPFInput) (*mcp.CallToolResult, generateCPFOutput, error) {
	count := 1
	if in.Count != nil {
		count = *in.Count
	}
	if count < 1 || count > maxBatch {
		return nil, generateCPFOutput{}, fmt.Errorf("count must be between 1 and %d", maxBatch)
	}
	format := true
	if in.Format != nil {
		format = *in.Format
	}

	var regions []int
	for _, uf := range in.States {
		code := strings.ToUpper(strings.TrimSpace(uf))
		digit, ok := cpfUFRegion[code]
		if !ok {
			return nil, generateCPFOutput{}, fmt.Errorf("invalid state %q: use a two-letter UF code (%s)", uf, strings.Join(ufCodes, ", "))
		}
		regions = append(regions, digit)
	}

	cpfs := make([]string, count)
	for i := range cpfs {
		cpfs[i] = generateCPF(format, regions)
	}
	return nil, generateCPFOutput{Count: count, CPFs: cpfs}, nil
}

func handleGenerateCNPJ(_ context.Context, _ *mcp.CallToolRequest, in generateCNPJInput) (*mcp.CallToolResult, generateCNPJOutput, error) {
	count := 1
	if in.Count != nil {
		count = *in.Count
	}
	if count < 1 || count > maxBatch {
		return nil, generateCNPJOutput{}, fmt.Errorf("count must be between 1 and %d", maxBatch)
	}
	format := true
	if in.Format != nil {
		format = *in.Format
	}

	cnpjs := make([]string, count)
	for i := range cnpjs {
		cnpjs[i] = generateCNPJ(format)
	}
	return nil, generateCNPJOutput{Count: count, CNPJs: cnpjs}, nil
}

func handleValidateCPF(_ context.Context, _ *mcp.CallToolRequest, in validateInput) (*mcp.CallToolResult, validateOutput, error) {
	return validateValues(in, 11, validCPF, formatCPF)
}

func handleValidateCNPJ(_ context.Context, _ *mcp.CallToolRequest, in validateInput) (*mcp.CallToolResult, validateOutput, error) {
	return validateValues(in, 14, validCNPJ, formatCNPJ)
}

func validateValues(in validateInput, expectedLen int, isValid func(string) bool, formatFn func(string) string) (*mcp.CallToolResult, validateOutput, error) {
	values := splitValues(in.Values)
	if len(values) == 0 {
		return nil, validateOutput{}, fmt.Errorf("values must contain at least one number")
	}
	if len(values) > maxBatch {
		return nil, validateOutput{}, fmt.Errorf("at most %d values are allowed per call (got %d)", maxBatch, len(values))
	}
	format := true
	if in.Format != nil {
		format = *in.Format
	}

	out := validateOutput{Results: make([]validateResult, 0, len(values))}
	for _, v := range values {
		valid := isValid(v)
		out.Results = append(out.Results, validateResult{
			Value:   normalizeForDisplay(v, format, expectedLen, formatFn),
			IsValid: valid,
		})
		if valid {
			out.Summary.Valid++
		} else {
			out.Summary.Invalid++
		}
	}
	out.Summary.Total = len(out.Results)
	return nil, out, nil
}

func splitValues(items []string) []string {
	var out []string
	for _, item := range items {
		parts := strings.FieldsFunc(item, func(r rune) bool {
			return r == ',' || r == ';' || r == '\n' || r == '\r'
		})
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func normalizeForDisplay(input string, format bool, expectedLen int, formatFn func(string) string) string {
	digits := digitsOnly(input)
	if format && len(digits) == expectedLen {
		return formatFn(digits)
	}
	if digits != "" {
		return digits
	}
	return strings.TrimSpace(input)
}

func main() {
	if err := newServer().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
