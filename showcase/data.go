package showcase

import (
	"fmt"
	"strings"
	"time"
)

// Task 是工作台里的一条任务。
type Task struct {
	ID       string
	Title    string
	Project  string
	Assignee string
	Priority string // 低 / 中 / 高
	Due      string // YYYY-MM-DD
	Status   string // 待办 / 进行中 / 已完成
}

// Member 是项目成员。
type Member struct {
	Name string
	Role string
}

// Milestone 是阶段里程碑。
type Milestone struct {
	Title    string
	Project  string
	Due      string
	Preconds int
	Progress float64
}

const (
	StatusTodo  = "待办"
	StatusDoing = "进行中"
	StatusDone  = "已完成"
	StatusLate  = "已逾期"
)

func seedTasks() []Task {
	return []Task{
		{ID: "t1", Title: "整理官网改版需求清单", Project: "官网改版 2.0", Assignee: "林工", Priority: "高", Due: "2026-12-31", Status: StatusDoing},
		{ID: "t2", Title: "完成数据平台接口评审", Project: "数据平台迁移", Assignee: "陈工", Priority: "高", Due: "2027-01-06", Status: StatusDoing},
		{ID: "t3", Title: "更新移动端设计规范", Project: "移动端 App v3", Assignee: "王工", Priority: "中", Due: "2027-01-09", Status: StatusDoing},
		{ID: "t4", Title: "梳理官网信息架构", Project: "官网改版 2.0", Assignee: "林工", Priority: "中", Due: "2026-12-31", Status: StatusTodo},
		{ID: "t5", Title: "迁移用户中心接口", Project: "数据平台迁移", Assignee: "陈工", Priority: "高", Due: "2027-01-03", Status: StatusTodo},
		{ID: "t6", Title: "补充接口文档目录", Project: "数据平台迁移", Assignee: "陈工", Priority: "中", Due: "2026-12-28", Status: StatusDoing},
		{ID: "t7", Title: "完成评审并归档纪要", Project: "官网改版 2.0", Assignee: "林工", Priority: "高", Due: "2026-12-26", Status: StatusDone},
		{ID: "t8", Title: "整理移动端埋点方案", Project: "移动端 App v3", Assignee: "王工", Priority: "中", Due: "2027-01-05", Status: StatusDoing},
		{ID: "t9", Title: "确认数据同步频率", Project: "数据平台迁移", Assignee: "陈工", Priority: "中", Due: "2027-01-12", Status: StatusTodo},
		{ID: "t10", Title: "归档项目周会纪要", Project: "官网改版 2.0", Assignee: "林工", Priority: "低", Due: "2026-12-24", Status: StatusDone},
	}
}

func seedMembers() []Member {
	return []Member{
		{Name: "林工", Role: "产品经理 · 项目 owner"},
		{Name: "陈工", Role: "后端工程师"},
		{Name: "王工", Role: "客户端工程师"},
		{Name: "赵工", Role: "测试与发布"},
	}
}

func seedMilestones() []Milestone {
	return []Milestone{
		{Title: "官网改版 2.0 · 设计定稿", Project: "官网改版 2.0", Due: "2027-01-09", Preconds: 4, Progress: 75},
		{Title: "数据平台迁移 · 迁移演练", Project: "数据平台迁移", Due: "2027-01-16", Preconds: 5, Progress: 40},
		{Title: "移动端 App v3 · 内测发布", Project: "移动端 App v3", Due: "2027-01-23", Preconds: 3, Progress: 20},
	}
}

func seedProjects() []string {
	return []string{"官网改版 2.0", "数据平台迁移", "移动端 App v3"}
}

func parseDay(s string) (time.Time, bool) {
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// dateOnly 截断到本地零点，避免时分秒干扰“逾期/本周”判断。
func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func (a *App) isOverdue(t Task) bool {
	if t.Status == StatusDone || t.Due == "" {
		return false
	}
	d, ok := parseDay(t.Due)
	if !ok {
		return false
	}
	return d.Before(a.today)
}

func (a *App) effectiveStatus(t Task) string {
	if a.isOverdue(t) {
		return StatusLate
	}
	return t.Status
}

func (a *App) weekEnd() time.Time {
	// 与前端 new Date() 的 getDay 语义一致：周日是本周最后一天，周日当天 +7 天。
	return a.today.AddDate(0, 0, 7-int(a.today.Weekday()))
}

func (a *App) dueThisWeek(t Task) bool {
	if t.Status == StatusDone || t.Due == "" {
		return false
	}
	d, ok := parseDay(t.Due)
	if !ok {
		return false
	}
	return !d.After(a.weekEnd())
}

func (a *App) counts() (doing, overdue, week int) {
	for _, t := range a.tasks {
		if t.Status == StatusDoing {
			doing++
		}
		if a.isOverdue(t) {
			overdue++
		}
		if a.dueThisWeek(t) {
			week++
		}
	}
	return
}

func (a *App) openCount() int {
	n := 0
	for _, t := range a.tasks {
		if t.Status != StatusDone {
			n++
		}
	}
	return n
}

func (a *App) tasksByStatus(status string) []Task {
	var out []Task
	for _, t := range a.tasks {
		if t.Status == status {
			out = append(out, t)
		}
	}
	return out
}

func (a *App) memberStats(name string) (total, doing int) {
	for _, t := range a.tasks {
		if t.Assignee != name {
			continue
		}
		total++
		if t.Status == StatusDoing {
			doing++
		}
	}
	return
}

func (a *App) completedCount() int {
	n := 0
	for _, t := range a.tasks {
		if t.Status == StatusDone {
			n++
		}
	}
	return n
}

func shortDay(s string) string {
	if len(s) >= 10 {
		return s[5:10]
	}
	return s
}

func priorityPreset(p string) string {
	switch p {
	case "高":
		return "red"
	case "中":
		return "orange"
	}
	return "default"
}

func statusPreset(s string) string {
	switch s {
	case StatusDoing:
		return "blue"
	case StatusDone:
		return "green"
	case StatusLate:
		return "red"
	}
	return "default"
}

func joinNonEmpty(parts ...string) string {
	var out []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

func fmtCount(n int) string { return fmt.Sprintf("%d", n) }
