package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
var reserved = regexp.MustCompile(`^(con|prn|aux|nul|com[1-9]|lpt[1-9])$`)
var lists = []string{"owns", "provides", "depends_on"}
var fields = []string{"name", "scope", "kind", "owns", "provides", "depends_on"}

type record map[string]any
type registry map[string]record

func validID(id string) error {
	if !idPattern.MatchString(id) || reserved.MatchString(id) {
		return fmt.Errorf("无效领域 ID %q，使用小写英文、数字和连字符，避开系统保留名", id)
	}
	return nil
}
func (d record) field(key string) string   { v, _ := d[key].(string); return v }
func (d record) items(key string) []string { v, _ := d[key].([]string); return v }
func (d record) normalize() error {
	id := d.field("id")
	if err := validID(id); err != nil {
		return err
	}
	for _, k := range []string{"name", "scope"} {
		if strings.TrimSpace(d.field(k)) == "" {
			return fmt.Errorf("%s 缺少 %s", id, k)
		}
	}
	if !slices.Contains([]string{"business", "platform"}, d.field("kind")) || !slices.Contains([]string{"active", "archived"}, d.field("status")) {
		return fmt.Errorf("%s 的 kind 或 status 无效", id)
	}
	for _, k := range []string{"owns", "provides", "depends_on", "evidence"} {
		v, exists := d[k]
		if k == "evidence" && !exists {
			continue
		}
		var values []string
		switch v := v.(type) {
		case []string:
			values = v
		case []any:
			values = make([]string, len(v))
			for i, item := range v {
				values[i], _ = item.(string)
			}
		default:
			return fmt.Errorf("%s 缺少列表 %s", id, k)
		}
		for i, item := range values {
			values[i] = strings.TrimSpace(item)
			if values[i] == "" {
				return fmt.Errorf("%s 的 %s 含空值", id, k)
			}
		}
		d[k] = values
	}
	return nil
}

func noLink(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("请核对符号链接 %s", path)
	}
	return nil
}
func loadRegistry(dir string) (registry, error) {
	records := registry{}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return records, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() && entry.Type()&fs.ModeSymlink == 0 {
			continue
		}
		folder := filepath.Join(dir, entry.Name())
		if err := noLink(folder); err != nil {
			return nil, err
		}
		path := filepath.Join(folder, "domain.json")
		if err := noLink(path); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var d record
		if err := decode(data, &d); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if err := d.normalize(); err != nil {
			return nil, err
		}
		if entry.Name() != d.field("id") {
			return nil, fmt.Errorf("%s 的 id 应为 %s", path, entry.Name())
		}
		records[entry.Name()] = d
	}
	return records, nil
}

// Dependencies precede dependents, so an interrupted import can be retried.
func (records registry) validate() ([]string, error) {
	owners := map[string]string{}
	graph := map[string][]string{}
	for _, key := range slices.Sorted(maps.Keys(records)) {
		d := records[key]
		if d.field("status") == "archived" {
			continue
		}
		graph[key] = d.items("depends_on")
		for _, other := range graph[key] {
			if records[other].field("status") != "active" {
				return nil, fmt.Errorf("%s 依赖无效或已归档的领域 %s", key, other)
			}
		}
		for _, asset := range d.items("owns") {
			if prev, ok := owners[asset]; ok {
				return nil, fmt.Errorf("%s 重复登记，归属涉及 %s 与 %s", asset, prev, key)
			}
			owners[asset] = key
		}
	}
	return dependencyOrder(graph)
}

func dependencyOrder(graph map[string][]string) ([]string, error) {
	var order []string
	visiting, done := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(k string) error {
		if done[k] {
			return nil
		}
		if visiting[k] {
			return fmt.Errorf("循环依赖涉及 %s", k)
		}
		visiting[k] = true
		for _, parent := range graph[k] {
			if err := visit(parent); err != nil {
				return err
			}
		}
		done[k] = true
		order = append(order, k)
		return nil
	}
	for _, key := range slices.Sorted(maps.Keys(graph)) {
		if err := visit(key); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func inventory(project string) error {
	skip := strings.Fields("node_modules dist build target vendor venv __pycache__ coverage")
	manifests := strings.Fields("pom.xml package.json pyproject.toml go.mod Cargo.toml build.gradle build.gradle.kts settings.gradle settings.gradle.kts CLAUDE.md AGENTS.md")
	fmt.Println("候选入口（按需用 Glob、Grep 和 Read 深入核对）")
	return filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == project {
			return nil
		}
		rel, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		name := entry.Name()
		lower := strings.ToLower(name)
		if entry.IsDir() {
			if strings.HasPrefix(name, ".") || slices.Contains(skip, name) || rel == "docs/domains" {
				return filepath.SkipDir
			}
			if rel == name {
				fmt.Println("顶层目录", name)
			}
		} else if entry.Type().IsRegular() && (slices.Contains(manifests, name) || strings.HasSuffix(lower, ".csproj") || strings.HasSuffix(lower, ".sln") || strings.HasPrefix(lower, "readme") || strings.HasPrefix(lower, "openapi") || strings.HasPrefix(lower, "swagger")) {
			fmt.Println(rel)
		}
		return nil
	})
}
func (records registry) merge(root *os.Root, plan []record) ([]string, error) {
	if len(plan) == 0 {
		return nil, errors.New("初始化清单应为非空 JSON 数组")
	}
	seen := map[string]bool{}
	added := map[string]bool{}
	for _, item := range plan {
		for k := range item {
			if k != "id" && k != "evidence" && !slices.Contains(fields, k) {
				return nil, fmt.Errorf("未知字段 %s", k)
			}
		}
		id := item.field("id")
		if err := validID(id); err != nil {
			return nil, err
		}
		if seen[id] {
			return nil, fmt.Errorf("清单重复定义 %s", id)
		}
		seen[id] = true
		if records[id] != nil {
			fmt.Println("保留已有登记", id)
			continue
		}
		d := newRecord(id)
		maps.Copy(d, item)
		if err := d.normalize(); err != nil {
			return nil, err
		}
		if len(d.items("evidence")) == 0 {
			return nil, fmt.Errorf("%s 缺少项目证据路径 evidence", id)
		}
		for _, name := range d.items("evidence") {
			path := filepath.FromSlash(strings.ReplaceAll(name, `\`, "/"))
			info, err := root.Stat(path)
			if !filepath.IsLocal(path) || err != nil || !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%s 的依据必须是项目内的现有文件 %s", id, name)
			}
		}
		records[id] = d
		added[id] = true
	}
	order, err := records.validate()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(order, func(k string) bool { return !added[k] }), nil
}
func newRecord(id string) record {
	d := record{"id": id, "kind": "business", "status": "active"}
	for _, field := range lists {
		d[field] = []string{}
	}
	return d
}
func (records registry) change(action, id string, opts options) error {
	if err := validID(id); err != nil {
		return err
	}
	d := records[id]
	if action == "create" {
		d = newRecord(id)
	} else if d == nil {
		return fmt.Errorf("领域 %s 尚未登记", id)
	}
	switch action {
	case "archive":
		d["status"] = "archived"
	case "restore":
		d["status"] = "active"
	default:
		for _, field := range fields {
			key := "--" + strings.ReplaceAll(field, "_", "-")
			if !opts.has(key) {
				continue
			}
			if slices.Contains(lists, field) {
				d[field] = opts[key]
			} else {
				d[field] = strings.TrimSpace(opts.value(key))
			}
		}
	}
	if err := d.normalize(); err != nil {
		return err
	}
	if action == "create" && records[id] != nil {
		existing, _ := encode(records[id])
		proposed, _ := encode(d)
		if !bytes.Equal(existing, proposed) {
			return fmt.Errorf("%s 已存在，请先查阅原记录，再使用 update 或 restore", id)
		}
	}
	records[id] = d
	_, err := records.validate()
	return err
}

func domains(project string, args []string, stdin io.Reader) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	action := args[0]
	args = args[1:]
	id := ""
	optionsSpec := map[string]string{}
	switch action {
	case "list":
	case "index":
		optionsSpec = map[string]string{"--check": "flag", "--with-ui": "repeat"}
	case "init":
		optionsSpec["--apply"] = "value"
	case "create", "update", "archive", "restore":
		if len(args) == 0 {
			return errors.New("缺少领域 ID")
		}
		id = args[0]
		args = args[1:]
		if action == "create" || action == "update" {
			optionsSpec = map[string]string{"--name": "value", "--scope": "value", "--kind": "value", "--owns": "list", "--provides": "list", "--depends-on": "list"}
		}
	default:
		return errors.New(usage)
	}
	opts, err := parse(args, optionsSpec)
	if err != nil {
		return err
	}
	var plan []record
	if opts.has("--apply") {
		var data []byte
		if file := opts.value("--apply"); file == "-" {
			data, err = io.ReadAll(stdin)
		} else {
			data, err = os.ReadFile(file)
		}
		if err != nil {
			return err
		}
		if err := decode(data, &plan); err != nil {
			return err
		}
	}
	root, err := os.OpenRoot(project)
	if err != nil {
		return err
	}
	defer root.Close()
	docs := filepath.Join(project, "docs")
	dir := filepath.Join(docs, "domains")
	for _, path := range []string{docs, dir} {
		if err := noLink(path); err != nil {
			return err
		}
	}
	listing := action == "list" || (action == "init" && !opts.has("--apply"))
	if !listing && !opts.has("--check") {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		lock, err := lockRegistry(dir)
		if err != nil {
			return err
		}
		defer lock.Close()
	}
	records, err := loadRegistry(dir)
	if err != nil {
		return err
	}
	var changed []string
	switch {
	case listing || action == "index":
		if _, err := records.validate(); err != nil {
			return err
		}
	case action == "init":
		changed, err = records.merge(root, plan)
		if err != nil {
			return err
		}
	default:
		if err := records.change(action, id, opts); err != nil {
			return err
		}
		changed = []string{id}
	}
	if listing {
		if action == "init" {
			if err := inventory(project); err != nil {
				return err
			}
		}
		if len(records) == 0 {
			fmt.Println("尚无登记领域")
		}
		for _, k := range slices.Sorted(maps.Keys(records)) {
			d := records[k]
			d["pm"] = k + "-pm"
			d["memory"] = "docs/domains/" + k + "/README.md"
			if err := json.NewEncoder(os.Stdout).Encode(d); err != nil {
				return err
			}
		}
		return nil
	}
	index := filepath.Join(docs, "INDEX.md")
	current, err := loadIndex(index)
	if err != nil {
		return err
	}
	for _, k := range changed {
		if err := writeRecord(dir, records[k], action == "create" || action == "init"); err != nil {
			return err
		}
	}
	return updateIndex(root, records, index, current, opts)
}
