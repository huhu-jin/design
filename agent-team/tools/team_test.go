package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}
func expect(t *testing.T, err error, part string) {
	t.Helper()
	if part == "" {
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("wanted %q, got %v", part, err)
	}
}
func setupTeam(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", "团队 目录")
	write(t, "团队 目录/teams/demo/config.json", `{"leadAgentId":"lead@demo","members":[{"name":"team-lead","agentId":"lead@demo"},{"name":"dev"},{"name":"qa"}]}`)
	expect(t, os.MkdirAll("团队 目录/tasks/demo", 0755), "")
}
func setTask(t *testing.T, id, owner, status string, deps ...string) {
	t.Helper()
	if deps == nil {
		deps = []string{}
	}
	data, err := encode(record{"id": id, "subject": "交付", "owner": owner, "status": status, "blockedBy": deps, "description": "private body"})
	expect(t, err, "")
	write(t, "团队 目录/tasks/demo/"+id+".json", string(data))
}
func check(t *testing.T, want string, args ...string) {
	t.Helper()
	expect(t, checkTeam(append([]string{"demo"}, args...)), want)
}
func TestHandoff(t *testing.T) {
	root := filepath.Join(t.TempDir(), "中文 项目")
	expect(t, os.Mkdir(root, 0755), "")
	call := func(want string, args ...string) { t.Helper(); expect(t, domains(root, args, nil), want) }
	call("", "init")
	if _, err := os.Stat(filepath.Join(root, "docs")); !os.IsNotExist(err) {
		t.Fatal("read-only init wrote docs")
	}
	write(t, filepath.Join(root, "docs/INDEX.md"), "# 手写\r\n")
	call("", "create", "game", "--name", "试玩", "--scope", "跳跃")
	call("", "update", "game", "--name", "游戏")
	for _, file := range []string{"PRD.md", "DEVELOPMENT.md", "TEST_CASES.md"} {
		write(t, filepath.Join(root, "docs/domains/game", file), "AC1")
	}
	call("", "index", "--with-ui", "game")
	call("README.md", "index", "--with-ui", "game", "--check")
	write(t, filepath.Join(root, "docs/domains/game/README.md"), "AC1 完成")
	call("ui/design.md", "index", "--with-ui", "game", "--check")
	write(t, filepath.Join(root, "docs/domains/game/ui/design.md"), "AC1")
	call("", "index", "--with-ui", "game")
	call("", "index", "--with-ui", "game", "--check")
	data, err := os.ReadFile(filepath.Join(root, "docs/INDEX.md"))
	expect(t, err, "")
	if !strings.HasPrefix(string(data), "# 手写\r\n\r\n") || !strings.Contains(string(data), "domains/game/ui/design.md") {
		t.Fatal(string(data))
	}
}
func TestPlanAndArchive(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "代码/a.js"), "hello")
	plan := "\ufeff" + `[{"id":"shop","name":"商城","scope":"订单","evidence":["代码/a.js"],"depends_on":["core"]},{"id":"core","name":"核心","scope":"基础","evidence":["代码/a.js"],"owns":["table:x"]}]`
	importPlan := func(body string) error {
		return domains(root, []string{"init", "--apply", "-"}, strings.NewReader(body))
	}
	expect(t, importPlan(strings.Replace(plan, "代码/a.js", "../bad", 1)), "项目内")
	expect(t, importPlan(plan), "")
	expect(t, importPlan(plan), "")
	expect(t, domains(root, []string{"archive", "core"}, nil), "依赖")
	expect(t, domains(root, []string{"update", "shop", "--owns", "table:x"}, nil), "重复登记")
	expect(t, domains(root, []string{"update", "core", "--depends-on", "shop"}, nil), "循环依赖")
	expect(t, domains(root, []string{"update", "shop", "--depends-on"}, nil), "")
	expect(t, domains(root, []string{"archive", "core"}, nil), "")
	expect(t, domains(root, []string{"restore", "core"}, nil), "")
	expect(t, domains(root, []string{"create", "con", "--name", "n", "--scope", "s"}, nil), "无效领域")
}
func TestConcurrentRegistration(t *testing.T) {
	root := t.TempDir()
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := domains(root, []string{"create", fmt.Sprintf("team%d", i), "--name", "团队", "--scope", "交付"}, nil); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	index, err := os.ReadFile(filepath.Join(root, "docs/INDEX.md"))
	expect(t, err, "")
	if strings.Count(string(index), "domain.json") != 5 {
		t.Fatal(string(index))
	}
}
func TestEmptyAndUnassigned(t *testing.T) {
	setupTeam(t)
	check(t, "为空")
	for _, owner := range []string{"", "main"} {
		setTask(t, "1", owner, "pending")
		check(t, "负责人")
	}
}
func TestBlockedQA(t *testing.T) {
	setupTeam(t)
	setTask(t, "1", "dev", "in_progress")
	setTask(t, "2", "qa", "pending", "1")
	check(t, "")
	check(t, "尚未完成", "--complete")
	for _, s := range []string{"in_progress", "completed"} {
		setTask(t, "2", "qa", s, "1")
		check(t, "前置任务 #1")
	}
	setTask(t, "1", "dev", "completed")
	check(t, "", "--complete")
}
func TestMissingAndCycle(t *testing.T) {
	setupTeam(t)
	setTask(t, "2", "qa", "pending", "1")
	check(t, "缺少前置")
	setTask(t, "1", "dev", "pending", "2")
	check(t, "循环依赖")
}
func TestAcceptanceAndDisappearance(t *testing.T) {
	setupTeam(t)
	setTask(t, "1", "dev", "pending")
	setTask(t, "2", "team-lead", "pending", "1")
	check(t, "", "--snapshot", "plan.json")
	args := []string{"--baseline", "plan.json", "--acceptance", "2"}
	check(t, "尚未完成", args...)
	setTask(t, "1", "dev", "completed")
	setTask(t, "2", "qa", "in_progress", "1")
	check(t, "Leader", args...)
	setTask(t, "2", "team-lead", "in_progress", "1")
	check(t, "", args...)
	expect(t, os.Remove("团队 目录/tasks/demo/1.json"), "")
	setTask(t, "2", "team-lead", "in_progress")
	check(t, "已消失", args...)
}
func TestPlanCoverage(t *testing.T) {
	setupTeam(t)
	setTask(t, "1", "team-lead", "pending", "4")
	setTask(t, "2", "dev", "pending")
	setTask(t, "3", "qa", "pending", "2")
	setTask(t, "4", "qa", "pending", "2")
	check(t, "#3 未接入", "--plan-acceptance", "1")
	setTask(t, "4", "qa", "pending", "3")
	check(t, "", "--plan-acceptance", "1", "--snapshot", "plan.json")
	setTask(t, "1", "team-lead", "in_progress", "4")
	setTask(t, "2", "dev", "completed")
	setTask(t, "3", "qa", "completed", "2")
	setTask(t, "4", "qa", "completed", "2")
	check(t, "#3 未接入", "--acceptance", "1", "--baseline", "plan.json")
}
func TestBadBaseline(t *testing.T) {
	setupTeam(t)
	setTask(t, "1", "main", "pending")
	check(t, "负责人", "--snapshot", "bad.json")
	setTask(t, "1", "team-lead", "in_progress")
	check(t, "派工快照存在问题", "--baseline", "bad.json")
}
func TestExclusiveSnapshot(t *testing.T) {
	setupTeam(t)
	setTask(t, "1", "dev", "completed")
	check(t, "", "--snapshot", "history.json")
	setTask(t, "1", "qa", "completed")
	if checkTeam([]string{"demo", "--snapshot", "history.json"}) == nil {
		t.Fatal("overwrote snapshot")
	}
	expect(t, os.RemoveAll("团队 目录/tasks"), "")
	data, err := os.ReadFile("history.json")
	expect(t, err, "")
	if strings.Contains(string(data), "private body") || !strings.Contains(string(data), `"owner": "dev"`) {
		t.Fatal(string(data))
	}
}
func TestWaitForCompletion(t *testing.T) {
	setupTeam(t)
	setTask(t, "1", "team-lead", "pending", "2")
	setTask(t, "2", "dev", "pending")
	check(t, "", "--plan-acceptance", "1", "--snapshot", "plan.json")
	args := []string{"--wait-complete", "1", "--baseline", "plan.json", "--snapshot", "final.json"}
	check(t, "超时", args...)
	setTask(t, "2", "dev", "completed")
	setTask(t, "1", "team-lead", "completed", "2")
	setTask(t, "3", "qa", "completed", "2")
	check(t, "未接入", args...)
	setTask(t, "1", "team-lead", "completed", "3")
	check(t, "", args...)
	expect(t, os.RemoveAll("团队 目录/tasks"), "")
	var final snapshot
	expect(t, readJSON("final.json", &final), "")
	if final.Gate != "1" || len(final.Tasks) != 3 || len(final.Issues) != 0 {
		t.Fatal(final)
	}
}
func TestReassignment(t *testing.T) {
	setupTeam(t)
	setTask(t, "1", "team-lead", "pending", "2")
	setTask(t, "2", "dev", "pending")
	check(t, "", "--plan-acceptance", "1", "--snapshot", "plan.json")
	setTask(t, "1", "team-lead", "in_progress", "2")
	setTask(t, "2", "qa", "completed")
	check(t, "", "--acceptance", "1", "--baseline", "plan.json", "--snapshot", "handoff.json")
	var out snapshot
	expect(t, readJSON("handoff.json", &out), "")
	if out.OwnerChanges["2"] != (change{"dev", "qa"}) {
		t.Fatal(out.OwnerChanges)
	}
}
