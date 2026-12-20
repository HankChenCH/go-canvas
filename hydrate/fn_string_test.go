package hydrate_test

// fn-string 字符串函数族(upper/lower/trim/substr/replace)求值单测:期望值
// 独立于实现写死(薄规格 canvas-semantics spec/expression.md §9 + 手算字面量),
// 断言面 = 公共求值器出入参。语料 v4.0 全量对表归 corpus_test.go 的 runner,
// 本文件补边界组合与语料未钉的 Go 侧锁定角落(先例 interpolation_test.go)。

import (
	"errors"
	"testing"

	"github.com/HankChenCH/go-canvas/hydrate"
)

func rowContext(v any) map[string]any {
	return map[string]any{"row": map[string]any{"v": v}}
}

func TestStringCaseFoldingIsAsciiOnly(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	cases := []struct {
		name     string
		template string
		context  map[string]any
		want     string
	}{
		{"upper 仅变换 ASCII 全角与汉字原样", "{{upper(row.v)}}", rowContext("ＡＢＣa中文"), "ＡＢＣA中文"},
		{"lower 仅变换 ASCII", "{{lower(row.v)}}", rowContext("MiXeD"), "mixed"},
		{"数值终端先字符串化再变换", "{{upper(row.v)}}", rowContext(98.5), "98.5"},
		{"缺字段空串信号", "{{upper(row.v)}}", map[string]any{"row": map[string]any{}}, ""},
		{"空值空串信号", "{{upper(row.v)}}", rowContext(""), ""},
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

func TestTrimSixCharsetLeavesFullwidth(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	cases := []struct {
		name  string
		value any
		want  string
	}{
		{"六字符集内空白剥离", " \t结业证\n", "结业证"},
		{"全角空白不在字符集原样保留", "　结业证　", "　结业证　"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := evaluator.Evaluate("{{trim(row.v)}}", rowContext(tc.value))
			if err != nil {
				t.Fatalf("意外报错: %v", err)
			}
			if got != tc.want {
				t.Errorf("输出 = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSubstrCodepointIndexing(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	cases := []struct {
		name     string
		template string
		context  map[string]any
		want     string
	}{
		{"start 起始到串尾", "{{substr(row.code, 1)}}", map[string]any{"row": map[string]any{"code": "A2026-001"}}, "2026-001"},
		{"start 加 length 截取", "{{substr(row.code, 0, 4)}}", map[string]any{"row": map[string]any{"code": "A2026-001"}}, "A202"},
		{"start 越界空串", "{{substr(row.code, 99)}}", map[string]any{"row": map[string]any{"code": "A2026-001"}}, ""},
		{"length 超界截到串尾", "{{substr(row.code, 5, 99)}}", map[string]any{"row": map[string]any{"code": "A2026-001"}}, "-001"},
		{"length 零空串", "{{substr(row.code, 2, 0)}}", map[string]any{"row": map[string]any{"code": "A2026-001"}}, ""},
		{"多字节按码点切非字节偏移", "{{substr(row.v, 1, 1)}}", rowContext("张三丰"), "三"},
		{"缺字段空串信号", "{{substr(row.code, 1)}}", map[string]any{"row": map[string]any{}}, ""},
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

func TestReplaceLiteralSubstringAllOccurrences(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	cases := []struct {
		name   string
		needle string
		to     string
		value  any
		want   string
	}{
		{"全部命中替换", "a", "X", "a-b-a", "X-b-X"},
		{"未命中原文直通", "zzz", "X", "a-b-a", "a-b-a"},
		{"替换串为空删除命中段", "a", "", "a-b-a", "-b-"},
		{"多字节字面量全匹配", "证书", "文凭", "结业证书", "结业文凭"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := evaluator.Evaluate("{{replace(row.v, '"+tc.needle+"', '"+tc.to+"')}}", rowContext(tc.value))
			if err != nil {
				t.Fatalf("意外报错: %v", err)
			}
			if got != tc.want {
				t.Errorf("输出 = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStringContainerOrBoolParamIsTypeMismatch(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	cases := []struct {
		name     string
		template string
		context  map[string]any
	}{
		{"数组落参数位", "{{upper(row.v)}}", rowContext([]any{"a"})},
		{"对象落参数位", "{{upper(row.v)}}", rowContext(map[string]any{"k": 1})},
		{"bool 落参数位", "{{upper(row.v)}}", rowContext(true)},
		{"substr 首参容器同判", "{{substr(row.v, 1)}}", rowContext([]any{"a"})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := evaluator.Evaluate(tc.template, tc.context); !errors.Is(err, hydrate.ErrExpressionTypeMismatch) {
				t.Errorf("err = %v, want expression_type_mismatch", err)
			}
		})
	}
}

func TestStringSignatureFaceIsSyntaxError(t *testing.T) {
	evaluator := hydrate.NewInterpolationEvaluator()
	code := map[string]any{"row": map[string]any{"code": "A2026-001"}}
	cases := []struct {
		name     string
		template string
		context  map[string]any
	}{
		{"upper 两参超签名", "{{upper(row.v, 1)}}", rowContext("a")},
		{"upper 首参写变换常量", "{{upper('gold')}}", rowContext("a")},
		{"substr 单参缺 start", "{{substr(row.code)}}", code},
		{"substr start 字符串字面量", "{{substr(row.code, '1')}}", code},
		{"substr start 写路径", "{{substr(row.code, row.start)}}", map[string]any{
			"row": map[string]any{"code": "A2026-001", "start": 1},
		}},
		{"substr 负号 start 文法面即拒", "{{substr(row.code, -1)}}", code},
		{"substr 负号 length 文法面即拒", "{{substr(row.code, 1, -2)}}", code},
		{"substr start 非整数数字", "{{substr(row.code, 2.5)}}", code},
		{"replace 两参缺 to", "{{replace(row.v, 'a')}}", rowContext("a-b-a")},
		{"replace 第二参写路径", "{{replace(row.v, row.from, 'X')}}", map[string]any{
			"row": map[string]any{"v": "a-b-a", "from": "a"},
		}},
		{"replace 第三参写路径", "{{replace(row.v, 'a', row.to)}}", map[string]any{
			"row": map[string]any{"v": "a-b-a", "to": "X"},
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
