package hydrate

import (
	"fmt"
	"strconv"
	"strings"
)

// 收集函数族(join/count):形态一写法——「数组路径 + 属性名/分隔符常量」,
// 薄规格 canvas-semantics spec/expression.md §8、语料 expression-eval v4.0
// fn-collection.json 钉死。首参数组值例外(签名层划界):数组合法进位,
// 标量/对象落该位反向 expression_type_mismatch(fn-number 族现钉不动);
// 值面继承缺字段空串分轴——首参路径未命中/null = 空串,文法/签名面 fail-fast

// callCollection join/count 分派:签名面校验(数据无关错误先于首参取值)→
// 首参数组值解析 → 按函数求值
func callCollection(name string, args []callArg, context map[string]any) (string, error) {
	if name == "join" {
		// join(数组路径, '属性名', '分隔符'):第二/三参须字符串字面量(先例 date 第二参)
		for _, arg := range args[1:] {
			if arg.kind != 's' {
				return "", callSyntaxErr("join 第二/三参须为字符串字面量")
			}
		}
	}
	items, err := resolveCollectionArg(args[0], context, name)
	if err != nil {
		return "", err
	}
	if items == nil {
		// 缺失/null = 空串信号(count 不出 0——「无此数组」与「有数组且为空」分例)
		return "", nil
	}
	if name == "count" {
		return strconv.Itoa(len(items)), nil
	}
	return joinColumn(items, args[1].value, args[2].value)
}

// resolveCollectionArg 首参数组值解析:路径遍历与 drillRaw 同语义(缺键/null →
// nil 信号、标量中途下钻同码),但终点按本族签名开例外——数组合法进位,
// 标量/对象 = 落数组位反向 type_mismatch(深路径列写法解析为标量落位同判)
func resolveCollectionArg(arg callArg, context map[string]any, name string) ([]any, error) {
	path := arg.value
	segments := strings.Split(path, ".")
	for _, segment := range segments {
		if segment == "" {
			return nil, callSyntaxErr("非法路径 " + path)
		}
	}
	base, rest, err := pathBase(segments, context)
	if err != nil {
		return nil, err
	}
	value := base
	for _, segment := range rest {
		if value == nil {
			return nil, nil // 中途缺失与缺字段同信号
		}
		switch v := value.(type) {
		case map[string]any:
			next, ok := v[segment]
			if !ok {
				return nil, nil // 缺字段信号
			}
			value = next
		case []any:
			index, ok := phpArrayIndex(segment)
			if !ok || index < 0 || index >= len(v) {
				return nil, nil // 数组键不存在 = 缺字段信号
			}
			value = v[index]
		default:
			return nil, fmt.Errorf("%w: %s", ErrExpressionTypeMismatch, path)
		}
	}
	switch v := value.(type) {
	case nil:
		return nil, nil
	case []any:
		return v, nil
	default:
		return nil, fmt.Errorf("%w: %s(%s)", ErrExpressionTypeMismatch, name, path)
	}
}

// joinColumn join 语义:逐元素按属性名取值、字符串化、以分隔符连接;元素非对象
// (含 null)或缺该属性 = 空串占位、分隔符照常;全部元素取值皆空(含属性名不命中
// 全元素)= 输出空串、分隔符残渣不输出(缺字段信号同形,「无物可拼」)
func joinColumn(items []any, attr, sep string) (string, error) {
	parts := make([]string, len(items))
	nonEmpty := false
	for i, item := range items {
		s, err := joinElementValue(item, attr)
		if err != nil {
			return "", err
		}
		if s != "" {
			nonEmpty = true
		}
		parts[i] = s
	}
	if !nonEmpty {
		return "", nil
	}
	return strings.Join(parts, sep), nil
}

// joinElementValue 单元素取值:对象按属性名取值(缺属性/null = 空串占位;容器值
// = 容器落标量位 type_mismatch,§2 字符串化不含容器),非对象 = 空串占位;
// bool 属性值按 PHP (string) 语义(stringify,§6 显式不保证区)
func joinElementValue(item any, attr string) (string, error) {
	obj, ok := item.(map[string]any)
	if !ok {
		return "", nil
	}
	value, present := obj[attr]
	if !present || value == nil {
		return "", nil
	}
	switch value.(type) {
	case map[string]any, []any:
		return "", fmt.Errorf("%w: 属性 %s 的值为容器", ErrExpressionTypeMismatch, attr)
	}
	return stringify(value), nil
}
