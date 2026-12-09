package qml

import "testing"

func TestQMLParsesDelegateTemplateAndModelRecords(t *testing.T) {
	root, err := ParseQML(`Window {
  width: 390
  height: 844
  ListView {
    id: list
    model: [
      { title: "Tidal Almanac", subtitle: "Low Orbit Choir" },
      { title: "Condensation", subtitle: "Aunt Fern's Radio" }
    ]
    delegate: ListItem {
      text: model.title
      secondary: model.subtitle
    }
  }
}`)
	if err != nil {
		t.Fatal(err)
	}
	lv := root.Children[0]
	if len(lv.Properties) < 2 {
		t.Fatalf("ListView properties = %+v", lv.Properties)
	}
	var delegate *Object
	var model []interface{}
	for _, p := range lv.Properties {
		switch p.Name {
		case "delegate":
			delegate = p.Object
		case "model":
			model, _ = p.Value.([]interface{})
		}
	}
	if delegate == nil || delegate.Type != "ListItem" {
		t.Fatalf("delegate = %+v, want a ListItem object", delegate)
	}
	if len(model) != 2 {
		t.Fatalf("model = %#v, want 2 records", model)
	}
	rec, ok := model[0].(map[string]interface{})
	if !ok || rec["title"] != "Tidal Almanac" {
		t.Fatalf("model record = %#v", model[0])
	}
	if got := delegate.Properties[0].Value; got != "model.title" {
		t.Fatalf("delegate binding = %#v", got)
	}
}
