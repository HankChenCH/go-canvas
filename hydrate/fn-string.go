package hydrate

import (
	"math"
	"strconv"
	"strings"
)

// 字符串函数族(upper/lower/trim/substr/replace 精简集),薄规格
// canvas-semantics spec/expression.md §9、语料 expression-eval v4.0
// fn-string.json 钉死。upper/lower 仅 ASCII 字母变换(全角字母/汉字不变换、
// 不损坏,双端零依赖共同子集);trim 六字符集(片段 trim 同款);substr 0 起始
// 码点索引、length 缺省到串尾;replace 字面量全替换。容器/bool 落参数位 =
// expression_type_mismatch(本族无 fn-collection 式例外);缺字段/null/空串 =
// 空串信号,fail-fast 仅限文法/签名面

// callString 字符串族分派:签名面校验(数据无关错误先于首参取值)→ 首参取值 →
// 按函数变换
func callString(name string, args []callArg, context map[string]any) (string, error) {
	switch name {
	case "substr":
		// substr(path, start[, length]):start/length 须无符号整数数字字面量——
		// 负号在文法层天然不进(负号开头被路径分支吞成路径实参),形态校验在此
		// 拒为签名错(先例 number-n-negative / number-n-non-integer)
		for _, arg := range args[1:] {
			if arg.kind != 'n' || !isAllDigits(arg.value) {
				return "", callSyntaxErr("substr start/length 须为无符号整数数字字面量")
			}
		}
	case "replace":
		// replace(path, 'from', 'to'):两常量均须字符串字面量(先例 join 第二/三参)
		for _, arg := range args[1:] {
			if arg.kind != 's' {
				return "", callSyntaxErr("replace 第二/三参须为字符串字面量")
			}
		}
	}

	value, err := resolveCallArgValue(args[0], context, name)
	if err != nil {
		return "", err
	}
	if value == nil {
		return "", nil
	}
	text, ok := value.(string)
	if !ok {
		text = numberFromAny(value) // 数值终端先字符串化再变换(spec §2)
	}
	if text == "" {
		return "", nil
	}
	switch name {
	case "upper":
		return asciiFold(text, 'a', 'A'), nil
	case "lower":
		return asciiFold(text, 'A', 'a'), nil
	case "trim":
		return phpTrim(text), nil
	case "substr":
		return callSubstr(text, args), nil
	default: // replace
		return strings.ReplaceAll(text, args[1].value, args[2].value), nil
	}
}

// asciiFold 仅 ASCII 字母大小写折转(from 档折入 to 档):UTF-8 多字节的续字节
// 恒 ≥ 0x80,字节级扫描天然不触碰多字节字符
func asciiFold(s string, from, to byte) string {
	b := []byte(s)
	for i := range b {
		if b[i] >= from && b[i] <= from+25 {
			b[i] = b[i] - from + to
		}
	}
	return string(b)
}

// callSubstr start/length 数字字面量转下标后按码点切取:位串超 int 统一同 PHP
// int cast 饱和(MaxInt ≥ 任何码点长 → 越界归宿在切取层统一裁决:越界 = 空串,
// length 超界截到串尾)
func callSubstr(text string, args []callArg) string {
	start, err := strconv.Atoi(args[1].value)
	if err != nil {
		start = math.MaxInt // 位串超 int:同 callNumber 饱和先例,越界交切取层裁决
	}
	length, hasLength := 0, false
	if len(args) > 2 {
		if parsed, err := strconv.Atoi(args[2].value); err == nil {
			length = parsed
		} else {
			length = math.MaxInt // 位串超 int:同 PHP int cast 饱和,按超界处理
		}
		hasLength = true
	}
	return substrCodepoints(text, start, length, hasLength)
}

// substrCodepoints 码点索引切取:start 0 起始、length 缺省到串尾;length 截到
// 串尾不越界;start 越界(≥ 码点长)或 length = 0 = 空串(数据态按值面宽松)
func substrCodepoints(text string, start, length int, hasLength bool) string {
	runes := []rune(text)
	if start < 0 || start >= len(runes) {
		return ""
	}
	end := len(runes)
	if hasLength {
		if length > len(runes)-start {
			length = len(runes) - start
		}
		end = start + length
	}
	return string(runes[start:end])
}
