package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/cloudwego/eino/compose"
)

// Only the lookup data is fixed; Eino compiles and executes the field mappings.
func TestReportWorkflow(t *testing.T) {
	type request struct{ StudentID int }
	type material struct {
		Student string
		Grades  []int
	}
	loadStudent := compose.InvokableLambda(func(_ context.Context, id int) (string, error) {
		if id != 1001 {
			return "", fmt.Errorf("学生不存在")
		}
		return "张三", nil
	})
	loadGrades := compose.InvokableLambda(func(_ context.Context, id int) ([]int, error) {
		if id != 1001 {
			return nil, fmt.Errorf("无成绩")
		}
		return []int{88, 72}, nil
	})
	summarize := compose.InvokableLambda(func(_ context.Context, in material) (string, error) {
		if len(in.Grades) != 2 || in.Student == "" {
			return "", fmt.Errorf("资料不完整")
		}
		return fmt.Sprintf("%s：平均分 %.1f", in.Student, float64(in.Grades[0]+in.Grades[1])/2), nil
	})
	w := compose.NewWorkflow[request, string]()
	w.AddLambdaNode("student", loadStudent).AddInput(compose.START, compose.FromField("StudentID"))
	w.AddLambdaNode("grades", loadGrades).AddInput(compose.START, compose.FromField("StudentID"))
	w.AddLambdaNode("report", summarize).
		AddInput("student", compose.ToField("Student")).
		AddInput("grades", compose.ToField("Grades"))
	w.End().AddInput("report")
	ctx := context.Background()
	flow, err := w.Compile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got, err := flow.Invoke(ctx, request{1001})
	if err != nil || got != "张三：平均分 80.0" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := flow.Invoke(ctx, request{999}); err == nil {
		t.Fatal("缺少学生不能出报告")
	}
}
