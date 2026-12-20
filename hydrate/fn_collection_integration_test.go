package hydrate_test

// fn-collection 集成级场景(spec 20261220-c9a6 两集成级验收场景,承载票 =
// 本票):真实协作者 = 默认求值器 + hydrate 全管线(graph → canvas → hydrate),
// 不引外部替身;场景形态 = 证书模板单元格直写函数调用、数据集裸给数组,
// 无宿主预拼字段(need 20261220-4be0 成功标准)。

import (
	"testing"

	"github.com/HankChenCH/go-canvas/canvas"
	"github.com/HankChenCH/go-canvas/hydrate"
	"github.com/HankChenCH/go-canvas/layer"
)

func attendeesDataset() map[string]any {
	return map[string]any{
		"attendees": []any{
			map[string]any{"name": "张三"},
			map[string]any{"name": "李四"},
		},
	}
}

func TestHydrateJoinRendersNameListWithoutHostPrejoin(t *testing.T) {
	text := layer.NewTextLayer(layer.WithSize(200, 30), layer.WithFont("", 12, "#000"))
	text.SetExpression("名单：{{join(attendees, 'name', '、')}}")

	hydrated, err := hydrate.NewHydrator(nil).Hydrate(
		canvas.New(320, 100, text), attendeesDataset())
	if err != nil {
		t.Fatalf("Hydrate: %v", err)
	}

	if got := hydrated.GetLayers()[0].(*layer.TextLayer).Text(); got != "名单：张三、李四" {
		t.Errorf("产物文本 = %q, want 名单：张三、李四", got)
	}
}

func TestHydrateCountRendersStudentCount(t *testing.T) {
	text := layer.NewTextLayer(layer.WithSize(200, 30), layer.WithFont("", 12, "#000"))
	text.SetExpression("共 {{count(attendees)}} 名学员")

	hydrated, err := hydrate.NewHydrator(nil).Hydrate(
		canvas.New(320, 100, text), attendeesDataset())
	if err != nil {
		t.Fatalf("Hydrate: %v", err)
	}

	if got := hydrated.GetLayers()[0].(*layer.TextLayer).Text(); got != "共 2 名学员" {
		t.Errorf("产物文本 = %q, want 共 2 名学员", got)
	}
}
