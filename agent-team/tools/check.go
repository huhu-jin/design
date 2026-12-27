package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type task struct {
	Subject   string   `json:"subject"`
	Owner     string   `json:"owner"`
	Status    string   `json:"status"`
	BlockedBy []string `json:"blockedBy"`
}
type change struct {
	From string `json:"from"`
	To   string `json:"to"`
}
type snapshot struct {
	Team         string            `json:"team"`
	Leader       string            `json:"leader"`
	Members      []string          `json:"members"`
	Tasks        map[string]task   `json:"tasks"`
	OwnerChanges map[string]change `json:"owner_changes,omitempty"`
	Gate         string            `json:"acceptance_id,omitempty"`
	Captured     string            `json:"captured_at"`
	Issues       []string          `json:"issues"`
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := decode(data, value); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}
func readTeam(root, name string) (*snapshot, error) {
	if !filepath.IsLocal(name) || name == "." || strings.ContainsAny(name, `/\:`) {
		return nil, errors.New("请传入单个团队名")
	}
	var config struct {
		Lead    string `json:"leadAgentId"`
		Members []struct {
			Name string `json:"name"`
			ID   string `json:"agentId"`
		} `json:"members"`
	}
	if err := readJSON(filepath.Join(root, "teams", name, "config.json"), &config); err != nil {
		return nil, err
	}
	s := &snapshot{Team: name, Tasks: map[string]task{}, Issues: []string{}}
	for _, m := range config.Members {
		if m.Name == "" || slices.Contains(s.Members, m.Name) {
			return nil, errors.New("成员名缺失或重复")
		}
		s.Members = append(s.Members, m.Name)
		if m.ID == config.Lead {
			s.Leader = m.Name
		}
	}
	if config.Lead == "" || s.Leader == "" {
		return nil, errors.New("成员表缺少 Leader")
	}
	dir := filepath.Join(root, "tasks", name)
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		var entry struct {
			ID string `json:"id"`
			task
		}
		entry.BlockedBy = []string{}
		if err := readJSON(filepath.Join(dir, f.Name()), &entry); err != nil {
			return nil, err
		}
		if entry.ID == "" || entry.ID+".json" != f.Name() {
			return nil, fmt.Errorf("任务 ID 与文件名不符：%s", f.Name())
		}
		if entry.BlockedBy == nil {
			return nil, fmt.Errorf("#%s 前置列表格式错误", entry.ID)
		}
		s.Tasks[entry.ID] = entry.task
	}
	if len(s.Tasks) == 0 {
		return nil, errors.New("共享任务表为空或不可用，请核对团队名、TaskList 和 PM 交接记录")
	}
	s.Captured = time.Now().UTC().Format(time.RFC3339Nano)
	return s, nil
}
func readBaseline(file, team string) (*snapshot, error) {
	if file == "" {
		return nil, nil
	}
	var plan snapshot
	if err := readJSON(file, &plan); err != nil {
		return nil, err
	}
	if plan.Team != team || len(plan.Tasks) == 0 {
		return nil, errors.New("派工快照须来自本团队并包含任务")
	}
	if len(plan.Issues) > 0 {
		return nil, errors.New("派工快照存在问题，请核实分工并重新采集")
	}
	for key, t := range plan.Tasks {
		if t.Owner == "" {
			return nil, fmt.Errorf("派工快照中的任务 #%s 缺少有效负责人", key)
		}
	}
	return &plan, nil
}
func (s *snapshot) issue(format string, args ...any) {
	s.Issues = append(s.Issues, fmt.Sprintf(format, args...))
}
func (s *snapshot) compare(plan *snapshot) {
	if plan == nil {
		return
	}
	if s.Gate != "" && plan.Gate != "" && s.Gate != plan.Gate {
		s.issue("总验收任务号与派工快照不一致")
	}
	for _, key := range slices.Sorted(maps.Keys(plan.Tasks)) {
		prev := plan.Tasks[key]
		now, ok := s.Tasks[key]
		if !ok {
			s.issue("派工快照中的任务 #%s 已消失", key)
			continue
		}
		if now.Owner != prev.Owner {
			if s.OwnerChanges == nil {
				s.OwnerChanges = map[string]change{}
			}
			s.OwnerChanges[key] = change{prev.Owner, now.Owner}
		}
	}
}
func (s *snapshot) checkGate(expected string) {
	gate := s.Tasks[s.Gate]
	if gate.Owner != s.Leader || gate.Status != expected {
		s.issue("总验收 #%s 应由 Leader 持有且处于 %s", s.Gate, expected)
	}
	seen := map[string]bool{}
	var visit func(string)
	visit = func(k string) {
		if seen[k] {
			return
		}
		seen[k] = true
		for _, dep := range s.Tasks[k].BlockedBy {
			visit(dep)
		}
	}
	visit(s.Gate)
	for _, k := range slices.Sorted(maps.Keys(s.Tasks)) {
		if !seen[k] {
			s.issue("#%s 未接入总验收 #%s 的前置依赖", k, s.Gate)
		}
	}
}
func (s *snapshot) validate(plan *snapshot, gateID, phase string) {
	s.Gate = gateID
	s.compare(plan)
	if gateID != "" {
		s.checkGate(phase)
	}
	graph := map[string][]string{}
	for _, k := range slices.Sorted(maps.Keys(s.Tasks)) {
		t := s.Tasks[k]
		graph[k] = t.BlockedBy
		if !slices.Contains(s.Members, t.Owner) {
			s.issue("#%s 负责人 %q 未登记", k, t.Owner)
		}
		switch t.Status {
		case "completed":
		case "pending", "in_progress":
			if phase == "completed" || phase == "in_progress" && k != gateID {
				s.issue("#%s 尚未完成", k)
			}
		default:
			s.issue("#%s 状态无效：%s", k, t.Status)
		}
		for _, dep := range t.BlockedBy {
			parent, ok := s.Tasks[dep]
			if !ok {
				s.issue("#%s 缺少前置任务 #%s", k, dep)
			} else if t.Status != "pending" && parent.Status != "completed" {
				s.issue("#%s 已进入 %s，前置任务 #%s 尚未完成", k, t.Status, dep)
			}
		}
	}
	if _, err := dependencyOrder(graph); err != nil {
		s.issue("任务%s", err)
	}
}
func (s *snapshot) report() {
	fmt.Printf("Leader %s  成员 %d  任务 %d  问题 %d\n", s.Leader, len(s.Members), len(s.Tasks), len(s.Issues))
	for _, k := range slices.Sorted(maps.Keys(s.OwnerChanges)) {
		c := s.OwnerChanges[k]
		fmt.Printf("核对交接 #%s  %s → %s\n", k, c.From, c.To)
	}
	for _, k := range slices.Sorted(maps.Keys(s.Tasks)) {
		t := s.Tasks[k]
		if t.Status != "pending" || !slices.Contains(s.Members, t.Owner) {
			continue
		}
		blocked := slices.ContainsFunc(t.BlockedBy, func(dep string) bool { return s.Tasks[dep].Status != "completed" })
		if !blocked {
			fmt.Printf("前置已满足 #%s  %s  %s\n", k, t.Owner, t.Subject)
		}
	}
}
func waitComplete(root, team string, plan *snapshot, timeout time.Duration) (*snapshot, error) {
	deadline := time.Now().Add(timeout)
	tracked := map[string]bool{}
	for {
		s, err := readTeam(root, team)
		var syntax *json.SyntaxError
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) && !errors.As(err, &syntax) {
				return nil, err
			}
		} else {
			for k := range tracked {
				if _, ok := s.Tasks[k]; !ok {
					return nil, fmt.Errorf("监测中任务消失：%s", k)
				}
			}
			initial := len(tracked) == 0
			finished := true
			for k, t := range s.Tasks {
				tracked[k] = true
				if t.Status != "completed" {
					finished = false
				}
			}
			if finished {
				s.validate(plan, plan.Gate, "completed")
			} else if initial {
				s.validate(plan, "", "")
			}
			if len(s.Issues) > 0 {
				return nil, errors.New(strings.Join(s.Issues, "，"))
			}
			if finished {
				return s, nil
			}
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, errors.New("等待任务完成超时，请复核未完成项和交接快照")
		}
		time.Sleep(min(remaining, 500*time.Millisecond))
	}
}
func checkTeam(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	team := args[0]
	opts, err := parse(args[1:], map[string]string{"--complete": "flag", "--plan-acceptance": "value", "--acceptance": "value", "--wait-complete": "value", "--snapshot": "value", "--baseline": "value"})
	if err != nil {
		return err
	}
	gate, phase := "", ""
	for mode, status := range map[string]string{"--complete": "completed", "--plan-acceptance": "pending", "--acceptance": "in_progress", "--wait-complete": "wait"} {
		if opts.has(mode) {
			if phase != "" {
				return errors.New("请选择一种检查模式")
			}
			phase = status
			gate = opts.value(mode)
		}
	}
	root := os.Getenv("CLAUDE_CONFIG_DIR")
	if root == "" || root == "~" || strings.HasPrefix(root, "~/") || strings.HasPrefix(root, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		if root == "" {
			root = filepath.Join(home, ".claude")
		} else {
			root = filepath.Join(home, strings.TrimLeft(root[1:], `/\`))
		}
	}
	file := opts.value("--snapshot")
	plan, err := readBaseline(opts.value("--baseline"), team)
	if err != nil {
		return err
	}
	var report *snapshot
	if phase == "wait" {
		seconds, e := strconv.ParseInt(gate, 10, 32)
		if e != nil || seconds <= 0 || plan == nil || plan.Gate == "" || file == "" {
			return errors.New("完成监测需要正整数秒数、--plan-acceptance 派工快照 --baseline 和 --snapshot")
		}
		if _, e = os.Lstat(file); !errors.Is(e, fs.ErrNotExist) {
			return fmt.Errorf("请核对快照路径，文件可能已存在：%s", file)
		}
		report, err = waitComplete(root, team, plan, time.Duration(seconds)*time.Second)
		if err != nil {
			return err
		}
	} else {
		report, err = readTeam(root, team)
		if err != nil {
			return err
		}
		report.validate(plan, gate, phase)
	}
	report.report()
	if file != "" {
		data, err := encode(report)
		if err != nil {
			return err
		}
		if err := save(file, data, true); err != nil {
			return err
		}
	}
	if len(report.Issues) > 0 {
		return errors.New(strings.Join(report.Issues, "\n"))
	}
	return nil
}
