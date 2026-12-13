package qml

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/widgets"
)

// listDelegateObject returns the `delegate: Type { ... }` template, if this
// ListView has one. Keeping the template as an Object (not a built widget) is
// what lets every model row get its own instance and its own model scope.
func listDelegateObject(obj *Object) *Object {
	for _, p := range obj.Properties {
		if p.Name == "delegate" && p.Object != nil {
			return p.Object
		}
	}
	return nil
}

func listRowHeight(obj *Object, delegate *Object) float32 {
	for _, p := range obj.Properties {
		if p.Name == "rowHeight" || p.Name == "itemHeight" {
			// QML integers parse as int here, not float64 — use the shared
			// numeric conversion or every authored row height is ignored and
			// the default 56 squeezes the delegate (artwork overlaps rows).
			if f, ok := toFloat32(p.Value); ok && f > 0 {
				return f
			}
		}
	}
	for _, p := range delegate.Properties {
		if p.Name == "height" {
			if f, ok := toFloat32(p.Value); ok && f > 0 {
				return f
			}
		}
	}
	return 56
}

// buildDelegateListViewWithBindings builds a ListView whose rows come from a
// single QML delegate. The delegate AST is copied for each model item, with
// `model.<field>` values substituted before the row is built; no JS expression
// engine is introduced.
func buildDelegateListViewWithBindings(obj *Object, delegate *Object, ctx *BindingContext, registry *BoundWidgetRegistry) meui.Widget {
	lv := widgets.NewDelegateListView()
	lv.SetRowHeight(listRowHeight(obj, delegate))

	for _, p := range obj.Properties {
		if p.Name == "delegate" {
			continue
		}
		switch p.Name {
		case "model":
			if arr, ok := p.Value.([]interface{}); ok {
				lv.SetModel(arr)
			}
		}
	}

	lv.SetDelegate(func(index int, item interface{}) meui.Widget {
		rowObj := cloneModelObject(delegate, item, index)
		rowCtx := NewBindingContext()
		rowReg := NewBoundWidgetRegistry()
		row, err := buildObjectWithBindings(rowObj, rowCtx, rowReg)
		if err != nil || row == nil {
			label := widgets.NewLabel()
			label.SetText(fmt.Sprintf("%v", item))
			return label
		}
		return row
	})

	applyCommonProperties(obj, lv)
	for _, p := range obj.Properties {
		if p.Name == "delegate" {
			continue
		}
		HandleProperty(lv, p.Name, p.Value)
	}
	setObjectWidget(obj, lv)
	if obj.ID != "" {
		registry.Register(obj.ID, lv)
		ctx.RegisterObject(obj)
	}
	return lv
}

// cloneModelObject copies the delegate tree and resolves model bindings in its
// scalar properties. Child objects keep their positions and their own model
// references (so a nested Label can say `text: model.title`).
func cloneModelObject(src *Object, item interface{}, index int) *Object {
	if src == nil {
		return nil
	}
	dst := &Object{Type: src.Type, ID: src.ID, Line: src.Line, Column: src.Column}
	dst.Properties = make([]Property, 0, len(src.Properties))
	for _, p := range src.Properties {
		cp := p
		if p.Object != nil {
			cp.Object = cloneModelObject(p.Object, item, index)
		}
		cp.Value = resolveModelValue(p.Value, item, index)
		dst.Properties = append(dst.Properties, cp)
	}
	dst.Children = make([]*Object, 0, len(src.Children))
	for _, ch := range src.Children {
		dst.Children = append(dst.Children, cloneModelObject(ch, item, index))
	}
	return dst
}

func resolveModelValue(v interface{}, item interface{}, index int) interface{} {
	switch x := v.(type) {
	case string:
		if x == "model" {
			return item
		}
		if x == "index" || x == "model.index" {
			return float64(index)
		}
		if strings.HasPrefix(x, "model.") {
			return modelField(item, strings.TrimPrefix(x, "model."))
		}
		return x
	case []interface{}:
		out := make([]interface{}, len(x))
		for i := range x {
			out[i] = resolveModelValue(x[i], item, index)
		}
		return out
	case map[string]interface{}:
		out := make(map[string]interface{}, len(x))
		for k, val := range x {
			out[k] = resolveModelValue(val, item, index)
		}
		return out
	default:
		return v
	}
}

func modelField(item interface{}, field string) interface{} {
	if field == "" {
		return item
	}
	switch m := item.(type) {
	case map[string]interface{}:
		var cur interface{} = m
		for _, part := range strings.Split(field, ".") {
			mm, ok := cur.(map[string]interface{})
			if !ok {
				return ""
			}
			cur = mm[part]
		}
		if cur == nil {
			return ""
		}
		return cur
	case map[string]string:
		return m[field]
	}
	// Go records are useful for non-QML callers and tests. Prefer an exact
	// exported field, then the lower-case QML spelling.
	rv := reflect.ValueOf(item)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	if rv.Kind() == reflect.Struct {
		for _, candidate := range []string{field, strings.Title(field)} {
			f := rv.FieldByName(candidate)
			if f.IsValid() && f.CanInterface() {
				return f.Interface()
			}
		}
	}
	return ""
}

// buildRepeaterChildren expands a Repeater into sibling widgets. Repeater is
// not a widget in Qt either: it contributes its delegated items to the parent.
func buildRepeaterChildren(obj *Object, ctx *BindingContext, registry *BoundWidgetRegistry) []meui.Widget {
	if obj == nil {
		return nil
	}
	var delegate *Object
	var raw interface{}
	for _, p := range obj.Properties {
		switch p.Name {
		case "delegate":
			if p.Object != nil {
				delegate = p.Object
			}
		case "model":
			raw = p.Value
		}
	}
	if delegate == nil {
		return nil
	}
	items := repeaterItems(raw)
	out := make([]meui.Widget, 0, len(items))
	for i, item := range items {
		rowObj := cloneModelObject(delegate, item, i)
		rowCtx := NewBindingContext()
		rowReg := NewBoundWidgetRegistry()
		w, err := buildObjectWithBindings(rowObj, rowCtx, rowReg)
		if err != nil || w == nil {
			continue
		}
		out = append(out, w)
	}
	return out
}

func repeaterItems(raw interface{}) []interface{} {
	switch v := raw.(type) {
	case []interface{}:
		return v
	case float64:
		n := int(v)
		if n < 0 {
			n = 0
		}
		out := make([]interface{}, n)
		for i := range out {
			out[i] = map[string]interface{}{"index": float64(i)}
		}
		return out
	case string:
		return []interface{}{v}
	}
	return nil
}
