package hydrate_test

// fn-collection 收集函数族(join/count)求值单测:期望值独立于实现写死
// (薄规格 canvas-semantics spec/expression.md §8 + 手算字面量),断言面 =
// 公共求值器出入参。语料 v4.0 全量对表归 corpus_test.go 的 runner,本文件
// 补边界组合与语料未钉的 Go 侧锁定角落(先例 interpolation_test.go 对齐单测)。

import (
	"errors"
	"testing"

	"github.com/HankChenCH/go-canvas/hydrate"
)

func joinContext(attendees any) map[string]any {
	return map[string]any{"attendees": attendees}
}

func TestJoinCollectsColumnJoinedBySeparator(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	cases := []struct {
		name     string
		template string
		context  map[string]any
		want     string
	}{
		{"两元素按属性取列以分隔符连接", "{{join(attendees, 'name', '、')}}", joinContext([]any{
			map[string]any{"name": "张三"}, map[string]any{"name": "李四"},
		}), "张三、李四"},
		{"单元素无分隔符插入", "{{join(attendees, 'name', '、')}}", joinContext([]any{
			map[string]any{"name": "张三"},
		}), "张三"},
		{"空数组无物可拼输出空串", "{{join(attendees, 'name', '、')}}", joinContext([]any{}), ""},
		{"中位元素缺属性空串占位分隔符照常", "{{join(attendees, 'name', '、')}}", joinContext([]any{
			map[string]any{"name": "张三"}, map[string]any{"other": 1}, map[string]any{"name": "王五"},
		}), "张三、、王五"},
		{"null 元素同缺属性占位尾随分隔符照常", "{{join(attendees, 'name', '、')}}", joinContext([]any{
			map[string]any{"name": "张三"}, nil,
		}), "张三、"},
		{"属性名全不命中输出空串不出分隔符残渣", "{{join(attendees, 'nama', '、')}}", joinContext([]any{
			map[string]any{"name": "张三"}, map[string]any{"name": "李四"},
		}), ""},
		{"首参路径未命中输出空串", "{{join(attendees, 'name', '、')}}", map[string]any{"orderNo": "A2026-001"}, ""},
		{"首参 null 同缺字段信号", "{{join(attendees, 'name', '、')}}", joinContext(nil), ""},
		{"元素属性值为数值按字符串化拼入", "{{join(attendees, 'n', '、')}}", joinContext([]any{
			map[string]any{"n": 98.5}, map[string]any{"n": 2},
		}), "98.5、2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := evaluator.Evaluate(tc.template, tc.context)
			if err != nil {
				t.Fatalf("意外报错: %v", err)
			}
			if got != tc.want {
				t.Errorf("输出 = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestJoinContainerAttributeValueIsTypeMismatch(t *testing.T) {
	// 元素属性值为容器 = 容器落标量位(§2 字符串化不含容器,语料未钉,
	// Go 侧按全契约划界锁定);元素为 bool 按 §2 stringifying(PHP (string) 语义,
	// §6 显式不保证区,锁现行为)
	evaluator := hydrate.NewInterpolationEvaluator()
	t.Run("容器属性值按容器落标量位报 type_mismatch", func(t *testing.T) {
		if _, err := evaluator.Evaluate("{{join(attendees, 'tags', '、')}}", joinContext([]any{
			map[string]any{"tags": []any{"a"}},
		})); !errors.Is(err, hydrate.ErrExpressionTypeMismatch) {
			t.Errorf("容器属性值 err = %v, want expression_type_mismatch", err)
		}
	})
	t.Run("bool 属性值按 PHP (string) 语义字符串化", func(t *testing.T) {
		got, err := evaluator.Evaluate("{{join(attendees, 'ok', '、')}}", joinContext([]any{
			map[string]any{"ok": true}, map[string]any{"ok": false},
		}))
		if err != nil {
			t.Fatalf("bool 属性值意外报错: %v", err)
		}
		if got != "1、" {
			t.Errorf("bool 属性值输出 = %q, want %q(PHP (string) 语义)", got, "1、")
		}
	})
}

func TestJoinScalarOrObjectFirstArgIsTypeMismatch(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	cases := []struct {
		name     string
		template string
		context  map[string]any
	}{
		{"标量落数组位", "{{join(attendees, 'name', '、')}}", joinContext("张三")},
		{"对象落数组位", "{{join(attendees, 'name', '、')}}", joinContext(map[string]any{"n": 1})},
		{"深路径列解析为标量落位同判", "{{join(users.profile.name, 'name', '、')}}", map[string]any{
			"users": map[string]any{"profile": map[string]any{"name": "张三"}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := evaluator.Evaluate(tc.template, tc.context); !errors.Is(err, hydrate.ErrExpressionTypeMismatch) {
				t.Errorf("err = %v, want expression_type_mismatch", err)
			}
		})
	}
}

func TestJoinSignatureFaceIsSyntaxError(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	attendees := joinContext([]any{map[string]any{"name": "张三"}})
	cases := []struct {
		name     string
		template string
		context  map[string]any
	}{
		{"第二参写路径", "{{join(attendees, row.attr, '、')}}", map[string]any{
			"attendees": []any{map[string]any{"name": "张三"}}, "row": map[string]any{"attr": "name"},
		}},
		{"第三参写数字", "{{join(attendees, 'name', 1)}}", attendees},
		{"两参缺分隔符", "{{join(attendees, 'name')}}", attendees},
		{"单参深路径简写先中三参签名", "{{join(users.profile.name)}}", map[string]any{
			"users": map[string]any{"profile": map[string]any{"name": "张三"}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := evaluator.Evaluate(tc.template, tc.context); !errors.Is(err, hydrate.ErrExpressionSyntaxError) {
				t.Errorf("err = %v, want expression_syntax_error", err)
			}
		})
	}
}

func TestCountCountsArrayElements(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	cases := []struct {
		name    string
		context map[string]any
		want    string
	}{
		{"两元素计数直书", joinContext([]any{
			map[string]any{"name": "张三"}, map[string]any{"name": "李四"},
		}), "2"},
		{"空数组计数为零", joinContext([]any{}), "0"},
		{"首参路径未命中空串信号", map[string]any{"orderNo": "A2026-001"}, ""},
		{"首参 null 同缺字段信号", joinContext(nil), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := evaluator.Evaluate("{{count(attendees)}}", tc.context)
			if err != nil {
				t.Fatalf("意外报错: %v", err)
			}
			if got != tc.want {
				t.Errorf("输出 = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCountScalarFirstArgIsTypeMismatch(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	if _, err := evaluator.Evaluate("{{count(attendees)}}", joinContext("张三")); !errors.Is(err, hydrate.ErrExpressionTypeMismatch) {
		t.Errorf("err = %v, want expression_type_mismatch", err)
	}
}
