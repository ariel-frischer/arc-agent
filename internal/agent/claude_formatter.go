package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	cclean "github.com/ariel-frischer/claude-clean/parser"
	"github.com/fatih/color"
)

const (
	CleanStyleDefault = "default"
	CleanStyleCompact = "compact"
	CleanStyleMinimal = "minimal"
	CleanStylePlain   = "plain"
	CleanStyleRaw     = "raw"
)

type CleanOutputOptions struct {
	Verbose     bool
	LineNumbers bool
	Style       string
}

func (o CleanOutputOptions) StyleOrDefault() string {
	style := strings.TrimSpace(o.Style)
	if style == "" {
		return CleanStyleDefault
	}
	return style
}

func (o CleanOutputOptions) RawEnabled() bool {
	return o.StyleOrDefault() == CleanStyleRaw
}

type ClaudeFormatter struct {
	opts   CleanOutputOptions
	writer io.Writer
	line   int
}

type ClaudeFormatterWriter struct {
	formatter *ClaudeFormatter
	buffer    []byte
}

func NewClaudeFormatter(opts CleanOutputOptions, writer io.Writer) *ClaudeFormatter {
	if writer == nil {
		writer = io.Discard
	}
	return &ClaudeFormatter{opts: opts, writer: writer}
}

func NewClaudeFormatterWriter(opts CleanOutputOptions, writer io.Writer) *ClaudeFormatterWriter {
	return &ClaudeFormatterWriter{
		formatter: NewClaudeFormatter(opts, writer),
		buffer:    make([]byte, 0, 4096),
	}
}

func (f *ClaudeFormatter) ProcessLine(line string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return
	}
	if f.opts.RawEnabled() {
		f.writeLine(line)
		return
	}

	var msg cclean.StreamMessage
	if err := json.Unmarshal([]byte(trimmed), &msg); err != nil {
		f.writeLine(line)
		return
	}
	f.line++
	f.writeMessage(&msg)
}

func (f *ClaudeFormatter) FormatReader(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, cclean.MaxBufferCapacity)
	for scanner.Scan() {
		f.ProcessLine(scanner.Text())
	}
	return scanner.Err()
}

func (f *ClaudeFormatter) writeMessage(msg *cclean.StreamMessage) {
	switch msg.Type {
	case "system":
		f.writeSystem(msg)
	case "assistant":
		f.writeAssistant(msg)
	case "user":
		f.writeUser(msg)
	case "result":
		f.writeResult(msg)
	default:
		f.writeLine(fmt.Sprintf("%s%s", f.label(statusLabel, strings.ToUpper(msg.Type)), f.lineSuffix()))
	}
}

func (f *ClaudeFormatter) writeSystem(msg *cclean.StreamMessage) {
	if f.opts.StyleOrDefault() == CleanStyleCompact {
		parts := []string{f.label(statusLabel, "SYS"+f.lineSuffix())}
		if msg.Subtype != "" {
			parts = append(parts, "["+msg.Subtype+"]")
		}
		if msg.Model != "" {
			parts = append(parts, msg.Model)
		}
		if msg.CWD != "" {
			parts = append(parts, "@"+msg.CWD)
		}
		f.writeLine(strings.Join(parts, " "))
		return
	}

	title := "SYSTEM"
	if msg.Subtype != "" {
		title += " [" + msg.Subtype + "]"
	}
	f.writeLine(f.label(statusLabel, title+f.lineSuffix()))
	f.writeIndented("Working Directory", msg.CWD)
	f.writeIndented("Model", firstNonEmpty(msg.Model, msg.ClaudeCodeVersion))
}

func (f *ClaudeFormatter) writeAssistant(msg *cclean.StreamMessage) {
	if msg.Message == nil {
		return
	}
	for _, block := range msg.Message.Content {
		switch block.Type {
		case "text":
			text := strings.TrimSpace(cclean.StripSystemReminders(block.Text))
			if text == "" {
				continue
			}
			f.writeText(agentLabel, "ASSISTANT", text, 100)
		case "tool_use":
			f.writeToolUse(block)
		}
	}
	if f.opts.Verbose && msg.Message.Usage != nil {
		f.writeUsage(msg.Message.Usage)
	}
}

func (f *ClaudeFormatter) writeToolUse(block cclean.ContentBlock) {
	title := "TOOL"
	if block.Name != "" {
		title += ": " + block.Name
	}
	if f.opts.StyleOrDefault() == CleanStyleCompact {
		f.writeLine(f.label(commandLabel, compactLine(title+f.lineSuffix(), 120)))
		return
	}
	f.writeLine(f.label(commandLabel, title+f.lineSuffix()))
	if f.opts.Verbose {
		f.writeIndented("ID", block.ID)
	}
	if block.Input != nil && f.opts.Verbose {
		for key, value := range block.Input {
			f.writeIndented(key, compactLine(fmt.Sprintf("%v", value), 200))
		}
	}
}

func (f *ClaudeFormatter) writeUser(msg *cclean.StreamMessage) {
	if msg.Message == nil {
		return
	}
	for _, block := range msg.Message.Content {
		if block.Type != "tool_result" {
			continue
		}
		content := strings.TrimSpace(cclean.StripSystemReminders(fmt.Sprint(block.Content)))
		if content == "" {
			content = "(no output)"
		}
		label := outputLabel("stdout")
		title := "TOOL RESULT"
		if block.IsError {
			label = errorLabel
			title = "TOOL RESULT ERROR"
		}
		f.writeText(label, title, content, 120)
	}
}

func (f *ClaudeFormatter) writeResult(msg *cclean.StreamMessage) {
	title := "RESULT: SUCCESS"
	label := statusLabel
	if msg.IsError {
		title = "RESULT: ERROR"
		label = errorLabel
	}
	parts := []string{f.label(label, title+f.lineSuffix())}
	if msg.NumTurns > 0 {
		parts = append(parts, fmt.Sprintf("turns=%d", msg.NumTurns))
	}
	if msg.DurationMS > 0 {
		parts = append(parts, fmt.Sprintf("%.2fs", float64(msg.DurationMS)/1000))
	}
	if msg.TotalCostUSD > 0 {
		parts = append(parts, fmt.Sprintf("$%.4f", msg.TotalCostUSD))
	}
	if msg.Usage != nil {
		parts = append(parts, fmt.Sprintf("in=%d out=%d", msg.Usage.InputTokens, msg.Usage.OutputTokens))
	}
	f.writeLine(strings.Join(parts, " "))
	if result := strings.TrimSpace(msg.Result); result != "" {
		f.writeLimited(result, 200)
	}
}

func (f *ClaudeFormatter) writeText(label *color.Color, title, text string, compactLimit int) {
	if f.opts.StyleOrDefault() == CleanStyleCompact {
		f.writeLine(f.label(label, title+f.lineSuffix()) + " " + compactLine(text, compactLimit))
		return
	}
	f.writeLine(f.label(label, title+f.lineSuffix()))
	f.writeLimited(text, 0)
}

func (f *ClaudeFormatter) writeUsage(usage *cclean.Usage) {
	parts := []string{fmt.Sprintf("Tokens: in=%d out=%d", usage.InputTokens, usage.OutputTokens)}
	if usage.CacheReadInputTokens > 0 {
		parts = append(parts, fmt.Sprintf("cache_read=%d", usage.CacheReadInputTokens))
	}
	if usage.CacheCreationInputTokens > 0 {
		parts = append(parts, fmt.Sprintf("cache_create=%d", usage.CacheCreationInputTokens))
	}
	f.writeLine("  " + strings.Join(parts, " "))
}

func (f *ClaudeFormatter) writeIndented(name, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}
	f.writeLine(fmt.Sprintf("  %s: %s", name, value))
}

func (f *ClaudeFormatter) writeLimited(text string, compactLimit int) {
	if compactLimit > 0 {
		f.writeLine("  " + compactLine(strings.ReplaceAll(text, "\n", " "), compactLimit))
		return
	}
	lines := strings.Split(text, "\n")
	for _, line := range limitedLines(lines) {
		f.writeLine("  " + line)
	}
}

func limitedLines(lines []string) []string {
	if len(lines) <= cclean.FirstLines+cclean.LastLines {
		return lines
	}
	limited := make([]string, 0, cclean.FirstLines+cclean.LastLines+1)
	limited = append(limited, lines[:cclean.FirstLines]...)
	limited = append(limited, fmt.Sprintf("... (%d more lines) ...", len(lines)-cclean.FirstLines-cclean.LastLines))
	limited = append(limited, lines[len(lines)-cclean.LastLines:]...)
	return limited
}

func (f *ClaudeFormatter) lineSuffix() string {
	if !f.opts.LineNumbers {
		return ""
	}
	return fmt.Sprintf(" (line %d)", f.line)
}

func (f *ClaudeFormatter) label(c *color.Color, text string) string {
	return c.Sprint(text)
}

func (f *ClaudeFormatter) writeLine(line string) {
	_, _ = fmt.Fprintln(f.writer, line)
}

func compactLine(text string, limit int) string {
	text = strings.TrimSpace(strings.Join(strings.Fields(text), " "))
	if limit > 0 && len(text) > limit {
		return text[:limit] + "..."
	}
	return text
}

func (w *ClaudeFormatterWriter) Write(p []byte) (int, error) {
	w.buffer = append(w.buffer, p...)
	for {
		idx := indexOfByte(w.buffer, '\n')
		if idx < 0 {
			break
		}
		line := string(w.buffer[:idx])
		w.buffer = w.buffer[idx+1:]
		w.formatter.ProcessLine(line)
	}
	return len(p), nil
}

func (w *ClaudeFormatterWriter) Flush() {
	if len(w.buffer) > 0 {
		w.formatter.ProcessLine(string(w.buffer))
		w.buffer = w.buffer[:0]
	}
}

func indexOfByte(data []byte, target byte) int {
	for i, value := range data {
		if value == target {
			return i
		}
	}
	return -1
}
