package main

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func buildTestBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "cpftool-mcp")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func connectSession(t *testing.T) *mcp.ClientSession {
	t.Helper()
	bin := buildTestBinary(t)
	client := mcp.NewClient(&mcp.Implementation{Name: "cpftool-test", Version: "1.0.0"}, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(bin)}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func callTool(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s) protocol error: %v", name, err)
	}
	return res
}

func decodeStructured[T any](t *testing.T, res *mcp.CallToolResult) T {
	t.Helper()
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", toolErrorText(res))
	}
	if len(res.Content) == 0 {
		t.Fatalf("result has no content")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok || strings.TrimSpace(tc.Text) == "" {
		t.Fatalf("result content is not non-empty text: %#v", res.Content[0])
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal structured content %s: %v", raw, err)
	}
	return out
}

func toolErrorText(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func expectToolError(t *testing.T, res *mcp.CallToolResult, wantSubstr string) {
	t.Helper()
	if !res.IsError {
		t.Fatalf("expected tool error containing %q, got success: %#v", wantSubstr, res.StructuredContent)
	}
	if text := toolErrorText(res); !strings.Contains(text, wantSubstr) {
		t.Fatalf("tool error = %q, want substring %q", text, wantSubstr)
	}
}

func TestMCPToolList(t *testing.T) {
	session := connectSession(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	list, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" {
			t.Errorf("tool %s has empty description", tool.Name)
		}
		if tool.InputSchema == nil {
			t.Errorf("tool %s has no input schema", tool.Name)
		}
		if tool.OutputSchema == nil {
			t.Errorf("tool %s has no output schema", tool.Name)
		}
	}
	for _, want := range []string{"generate_cpf", "validate_cpf", "generate_cnpj", "validate_cnpj"} {
		if !slices.Contains(names, want) {
			t.Errorf("tool %q not listed; got %v", want, names)
		}
	}
	if len(names) != 4 {
		t.Errorf("expected exactly 4 tools, got %v", names)
	}
}

func TestMCPGenerateCPF(t *testing.T) {
	session := connectSession(t)

	res := decodeStructured[generateCPFOutput](t, callTool(t, session, "generate_cpf", map[string]any{
		"count":  5,
		"states": []string{"SP"},
	}))
	if res.Count != 5 || len(res.CPFs) != 5 {
		t.Fatalf("count = %d, len(cpfs) = %d, want 5", res.Count, len(res.CPFs))
	}
	for _, cpf := range res.CPFs {
		if !cpfFormattedRe.MatchString(cpf) {
			t.Errorf("CPF %q is not formatted", cpf)
		}
		if !validCPF(cpf) {
			t.Errorf("generated CPF %q is invalid", cpf)
		}
		if cpf[10] != '1' { // digit index 8 in raw digits: "XXX.XXX.XXX-XX" -> index 10 is the 9th digit
			t.Errorf("SP CPF %q has fiscal region digit %c, want 1", cpf, cpf[10])
		}
	}

	raw := decodeStructured[generateCPFOutput](t, callTool(t, session, "generate_cpf", map[string]any{
		"count":  2,
		"format": false,
		"states": []string{"sc", "PR"},
	}))
	for _, cpf := range raw.CPFs {
		if !raw11Re.MatchString(cpf) {
			t.Errorf("raw CPF %q is not 11 digits", cpf)
		}
		if !validCPF(cpf) {
			t.Errorf("generated CPF %q is invalid", cpf)
		}
		if cpf[8] != '6' {
			t.Errorf("SC/PR CPF %q has fiscal region digit %c, want 6", cpf, cpf[8])
		}
	}

	defaults := decodeStructured[generateCPFOutput](t, callTool(t, session, "generate_cpf", map[string]any{}))
	if defaults.Count != 1 || len(defaults.CPFs) != 1 || !validCPF(defaults.CPFs[0]) {
		t.Errorf("default generate_cpf = %+v, want 1 valid formatted CPF", defaults)
	}
}

func TestMCPGenerateCNPJ(t *testing.T) {
	session := connectSession(t)

	res := decodeStructured[generateCNPJOutput](t, callTool(t, session, "generate_cnpj", map[string]any{"count": 4}))
	if res.Count != 4 || len(res.CNPJs) != 4 {
		t.Fatalf("count = %d, len(cnpjs) = %d, want 4", res.Count, len(res.CNPJs))
	}
	for _, cnpj := range res.CNPJs {
		if !cnpjFormattedRe.MatchString(cnpj) {
			t.Errorf("CNPJ %q is not formatted", cnpj)
		}
		if !validCNPJ(cnpj) {
			t.Errorf("generated CNPJ %q is invalid", cnpj)
		}
	}

	raw := decodeStructured[generateCNPJOutput](t, callTool(t, session, "generate_cnpj", map[string]any{
		"count":  3,
		"format": false,
	}))
	for _, cnpj := range raw.CNPJs {
		if !raw14Re.MatchString(cnpj) {
			t.Errorf("raw CNPJ %q is not 14 digits", cnpj)
		}
		if !validCNPJ(cnpj) {
			t.Errorf("generated CNPJ %q is invalid", cnpj)
		}
	}
}

func TestMCPValidateCPF(t *testing.T) {
	session := connectSession(t)

	res := decodeStructured[validateOutput](t, callTool(t, session, "validate_cpf", map[string]any{
		"values": []string{"319.982.747-05, 123.456.789-00", "11111111111", "41950456900"},
	}))
	if res.Summary != (validateSummary{Total: 4, Valid: 2, Invalid: 2}) {
		t.Fatalf("summary = %+v, want total 4 valid 2 invalid 2", res.Summary)
	}
	want := []validateResult{
		{Value: "319.982.747-05", IsValid: true},
		{Value: "123.456.789-00", IsValid: false},
		{Value: "111.111.111-11", IsValid: false},
		{Value: "419.504.569-00", IsValid: true},
	}
	if !slices.Equal(res.Results, want) {
		t.Errorf("results = %+v, want %+v", res.Results, want)
	}

	raw := decodeStructured[validateOutput](t, callTool(t, session, "validate_cpf", map[string]any{
		"values": []string{"319.982.747-05"},
		"format": false,
	}))
	if len(raw.Results) != 1 || raw.Results[0].Value != "31998274705" || !raw.Results[0].IsValid {
		t.Errorf("raw validate_cpf = %+v, want value 31998274705 valid", raw.Results)
	}
}

func TestMCPValidateCNPJ(t *testing.T) {
	session := connectSession(t)

	res := decodeStructured[validateOutput](t, callTool(t, session, "validate_cnpj", map[string]any{
		"values": []string{"95.811.069/0676-05", "12.345.678/0001-90", "98765432000110"},
	}))
	if res.Summary != (validateSummary{Total: 3, Valid: 1, Invalid: 2}) {
		t.Fatalf("summary = %+v, want total 3 valid 1 invalid 2", res.Summary)
	}
	want := []validateResult{
		{Value: "95.811.069/0676-05", IsValid: true},
		{Value: "12.345.678/0001-90", IsValid: false},
		{Value: "98.765.432/0001-10", IsValid: false},
	}
	if !slices.Equal(res.Results, want) {
		t.Errorf("results = %+v, want %+v", res.Results, want)
	}
}

func TestMCPToolErrors(t *testing.T) {
	session := connectSession(t)

	expectToolError(t, callTool(t, session, "generate_cpf", map[string]any{"count": 101}), "between 1 and 100")
	expectToolError(t, callTool(t, session, "generate_cpf", map[string]any{"count": 0}), "between 1 and 100")
	expectToolError(t, callTool(t, session, "generate_cpf", map[string]any{"states": []string{"XX"}}), "invalid state")
	expectToolError(t, callTool(t, session, "generate_cnpj", map[string]any{"count": 101}), "between 1 and 100")

	expectToolError(t, callTool(t, session, "validate_cpf", map[string]any{"values": []string{}}), "at least one")
	expectToolError(t, callTool(t, session, "validate_cnpj", map[string]any{"values": []string{" , "}}), "at least one")

	many := make([]string, 101)
	for i := range many {
		many[i] = "31998274705"
	}
	expectToolError(t, callTool(t, session, "validate_cpf", map[string]any{"values": many}), "at most 100")
}
