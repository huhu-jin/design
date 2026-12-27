package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const begin = "<!-- agent-team:domains:start -->"
const end = "<!-- agent-team:domains:end -->"

var documents = []struct{ title, path string }{
	{"交接", "README.md"}, {"PM 产品文档", "PRD.md"}, {"Coder 开发文档", "DEVELOPMENT.md"}, {"QA 测试用例", "TEST_CASES.md"}, {"UI 设计文档", "ui/design.md"},
}

func handoffBody(d record) string {
	var b strings.Builder
	b.WriteString("## 现有依据\n\n")
	for _, p := range d.items("evidence") {
		fmt.Fprintf(&b, "- `%s`\n", p)
	}
	b.WriteString("\n## 业务规则和接口\n\n## 决策及依据\n\n## 验收版本与证据\n\n## 未决事项、下一步与负责人\n")
	return b.String()
}
func writeRecord(dir string, d record, initialize bool) error {
	key := d.field("id")
	folder := filepath.Join(dir, key)
	if err := noLink(folder); err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0755); err != nil {
		return err
	}
	if initialize {
		memory := filepath.Join(folder, "README.md")
		if err := noLink(memory); err != nil {
			return err
		}
		if _, err := os.Stat(memory); errors.Is(err, fs.ErrNotExist) {
			if err := save(memory, []byte("# "+d.field("name")+"\n\n"+handoffBody(d)), true); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	data, err := encode(d)
	if err != nil {
		return err
	}
	if err := save(filepath.Join(folder, "domain.json"), data, false); err != nil {
		return err
	}
	fmt.Printf("%s  %s  docs/domains/%s/domain.json\n", key, d.field("status"), key)
	return nil
}
func ready(root *os.Root, path string, d record) bool {
	info, err := root.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	data, err := root.ReadFile(path)
	if err != nil {
		return false
	}
	text := strings.TrimSpace(strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n"))
	if filepath.Base(path) == "README.md" {
		_, body, _ := strings.Cut(text, "\n")
		if strings.TrimSpace(body) == strings.TrimSpace(handoffBody(d)) {
			return false
		}
	}
	return text != ""
}
func loadIndex(path string) (string, error) {
	if err := noLink(path); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	text := string(data)
	if strings.Contains(text, begin) || strings.Contains(text, end) {
		if strings.Count(text, begin) != 1 || strings.Count(text, end) != 1 || strings.Index(text, end) < strings.Index(text, begin) {
			return "", errors.New("请修复 INDEX.md 中的领域索引标记")
		}
	}
	return text, nil
}
func updateIndex(root *os.Root, records registry, path, current string, opts options) error {
	ui := opts["--with-ui"]
	for _, id := range ui {
		if records[id].field("status") != "active" {
			return fmt.Errorf("未登记或已归档的 UI 领域 %s", id)
		}
	}
	columns := []string{"领域", "状态"}
	for _, doc := range documents {
		columns = append(columns, doc.title)
	}
	lines := []string{begin, "| " + strings.Join(columns, " | ") + " |", "|" + strings.Repeat(" --- |", len(columns))}
	var missing []string
	for _, key := range slices.Sorted(maps.Keys(records)) {
		d := records[key]
		active := d.field("status") == "active"
		status := "归档"
		if active {
			status = "在用"
		}
		name := strings.ReplaceAll(strings.Join(strings.Fields(d.field("name")), " "), "|", `\|`)
		folder := "domains/" + key + "/"
		row := []string{"[" + name + "](" + folder + "domain.json)", status}
		for _, doc := range documents {
			rel := folder + doc.path
			label := "—"
			if ready(root, "docs/"+rel, d) {
				label = "[" + doc.title + "](" + rel + ")"
			} else if active && (doc.path != "ui/design.md" || slices.Contains(ui, key)) {
				label = "待补"
				missing = append(missing, "docs/"+rel)
			}
			row = append(row, label)
		}
		lines = append(lines, "| "+strings.Join(row, " | ")+" |")
	}
	nl := "\n"
	if strings.Contains(current, "\r\n") {
		nl = "\r\n"
	}
	block := strings.Join(append(lines, end), nl)
	var updated string
	if start := strings.Index(current, begin); start >= 0 {
		updated = current[:start] + block + current[strings.Index(current, end)+len(end):]
	} else {
		intro := strings.TrimRight(current, "\r\n")
		if current == "" {
			intro = "# 项目文档索引"
		}
		updated = intro + nl + nl + block + nl
	}
	if opts.has("--check") {
		if current != updated {
			missing = append(missing, "docs/INDEX.md 需要刷新")
		}
		if len(missing) > 0 {
			return errors.New("交接检查未通过：" + strings.Join(missing, "，"))
		}
	} else if current != updated {
		if err := save(path, []byte(updated), false); err != nil {
			return err
		}
	}
	fmt.Printf("docs/INDEX.md  领域 %d  待补文档 %d\n", len(records), len(missing))
	return nil
}
