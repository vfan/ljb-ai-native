package main

import (
	"strings"
	"testing"
)

func TestAnswer(t *testing.T) {
	got := answer(2026)
	for _, want := range []string{"张三（1001）", "数学 88，数据结构 72", "平均分 80，最低分 72", "可申请，不保证获奖", "[1] 2026 年奖学金申请办法", "平均分≥80，单科≥70"} {
		if !strings.Contains(got, want) {
			t.Errorf("缺少 %q：%s", want, got)
		}
	}
	if got := answer(2027); got != "未找到可引用的 2027 年奖学金规则，无法判断申请资格。" {
		t.Error(got)
	}
}

func TestFilters(t *testing.T) {
	for _, keyword := range []string{"内部评审", "助学金", ""} {
		if r := retrieveRule(2026, "student", keyword); r != nil {
			t.Errorf("不应命中：%+v", r)
		}
	}
}

func TestThresholds(t *testing.T) {
	r := retrieveRule(2026, "student", "奖学金")
	for _, tc := range []struct {
		math, ds int
		want     string
	}{
		{90, 70, "可申请"},
		{89, 70, "未达到"},
		{95, 69, "未达到"},
	} {
		got := render(2026, &grades{"1001", "张三", tc.math, tc.ds}, r)
		if !strings.Contains(got, tc.want) {
			t.Error(got)
		}
	}
	if got := render(2026, loadGrades("unknown"), r); !strings.Contains(got, "缺少成绩") {
		t.Error(got)
	}
}
