package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type grades struct {
	id, name             string
	math, dataStructures int
}

func loadGrades(id string) *grades {
	if id != "1001" {
		return nil
	}
	return &grades{id, "张三", 88, 72}
}

type rule struct {
	year                   int
	role, title            string
	minAverage, minSubject int
}

// 先限制可见范围，再在标题中匹配关键词。阈值与引用来自同一条记录。
func retrieveRule(year int, role, keyword string) *rule {
	docs := []rule{
		{2026, "staff", "奖学金内部评审演练", 90, 85},
		{2026, "student", "奖学金申请办法（教学示例）第 3 条", 80, 70},
	}
	for _, doc := range docs {
		if doc.year == year && doc.role == role && keyword != "" && strings.Contains(doc.title, keyword) {
			return &doc
		}
	}
	return nil
}

func answer(year int) string {
	scores := make(chan *grades, 1)
	rules := make(chan *rule, 1)
	go func() { scores <- loadGrades("1001") }()
	go func() { rules <- retrieveRule(year, "student", "奖学金") }()
	return render(year, <-scores, <-rules)
}

func render(year int, g *grades, r *rule) string {
	if r == nil || r.year != year {
		return fmt.Sprintf("未找到可引用的 %d 年奖学金规则，无法判断申请资格。", year)
	}
	if g == nil {
		return "缺少成绩，无法判断申请资格。"
	}
	avg := float64(g.math+g.dataStructures) / 2
	lowest := min(g.math, g.dataStructures)
	verdict := "未达到申请条件。"
	if avg >= float64(r.minAverage) && lowest >= r.minSubject {
		verdict = "可申请，不保证获奖。"
	}
	return fmt.Sprintf("%s（%s）：数学 %d，数据结构 %d，平均分 %g，最低分 %d。\n结论：%s [1]\n[1] %d 年%s：平均分≥%d，单科≥%d。",
		g.name, g.id, g.math, g.dataStructures, avg, lowest, verdict, r.year, r.title, r.minAverage, r.minSubject)
}

func main() {
	var year int
	if len(os.Args) == 2 {
		year, _ = strconv.Atoi(os.Args[1])
	}
	if year < 1000 || year > 9999 {
		fmt.Fprintln(os.Stderr, "用法：go run ./policy <年份>，例如 2026")
		os.Exit(2)
	}
	fmt.Println(answer(year))
}
