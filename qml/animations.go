package qml

import (
	"strings"
	"sync"
	"time"

	"github.com/sixnineone/meui"
	"github.com/sixnineone/meui/theme"
)

// Qt-QML animation types in the loader. These objects are not widgets:
// PropertyAnimation/NumberAnimation/ColorAnimation/PauseAnimation/
// SequentialAnimation/ParallelAnimation build meui animation values;
// Behavior attaches an implicit animation to its parent item;
// State/Transition are collected by the parent and applied on state
// change (wired in Go via view.ApplyQMLState by id).
//
// QML forms supported:
//
//	PropertyAnimation { target: box; property: "opacity"; to: 0.5; duration: 200 }
//	NumberAnimation   { target: box; property: "width";   to: 200; duration: 200; easing.type: Easing.OutCubic }
//	Behavior on width { NumberAnimation { duration: 200 } }
//	State { name: "big"; PropertyChanges { target: box; width: 200 } }
//	Transition { NumberAnimation { properties: "width"; duration: 200 } }
//
// Target/property values follow the loader's existing conventions:
// `target: box` resolves through the bound registry id, bare strings
// stay strings. Unknown easing names fall back to EaseStandard.

func isAnimationType(t string) bool {
	// "Behavior on <prop>" is a single type token in this parser.
	if strings.HasPrefix(t, "Behavior on ") || t == "Behavior" {
		return true
	}
	switch t {
	case "PropertyAnimation", "NumberAnimation", "ColorAnimation",
		"PauseAnimation", "SequentialAnimation", "ParallelAnimation",
		"Behavior", "State", "Transition", "PropertyChanges":
		return true
	}
	return false
}

func animPropFloat(obj *Object, name string) (float32, bool) {
	for _, p := range obj.Properties {
		if p.Name == name {
			return toFloat32(p.Value)
		}
	}
	return 0, false
}

func animPropString(obj *Object, name string) (string, bool) {
	for _, p := range obj.Properties {
		if p.Name == name {
			if s, ok := p.Value.(string); ok {
				return s, true
			}
		}
	}
	return "", false
}

func animEasing(obj *Object) theme.Easing {
	if s, ok := animPropString(obj, "easing.type"); ok {
		switch s {
		case "Easing.InCubic", "InCubic":
			return theme.EaseAccelerate
		case "Easing.OutCubic", "OutCubic", "Easing.OutQuad":
			return theme.EaseDecelerate
		case "Easing.Linear", "Linear":
			return theme.EaseLinear
		case "Easing.OutBack", "OutBack":
			return theme.EaseSpring
		}
	}
	return theme.EaseStandard
}

func animDuration(obj *Object, defMS float32) time.Duration {
	if f, ok := animPropFloat(obj, "duration"); ok && f > 0 {
		return time.Duration(f * float32(time.Millisecond))
	}
	return time.Duration(defMS * float32(time.Millisecond))
}

// resolveAnimTarget resolves a `target:` property value to a widget via
// the binding registry (ids), falling back to the parent object widget.
func resolveAnimTarget(obj *Object, reg *BoundWidgetRegistry, parent meui.Widget) meui.Widget {
	for _, p := range obj.Properties {
		if p.Name != "target" {
			continue
		}
		switch v := p.Value.(type) {
		case string:
			if reg != nil {
				if w := reg.Get(v); w != nil {
					return w
				}
			}
		case meui.Widget:
			return v
		}
	}
	return parent
}

// buildAnimationObject builds an animation value for obj. Returns nil
// for non-animation types. autoStart honours `running: true`.
func buildAnimationObject(obj *Object, reg *BoundWidgetRegistry, parent meui.Widget) meui.Animatable {
	target := resolveAnimTarget(obj, reg, parent)
	prop, _ := animPropString(obj, "property")
	to, _ := animPropFloat(obj, "to")
	from, hasFrom := animPropFloat(obj, "from")
	running := false
	if b, ok := animPropBool(obj, "running"); ok {
		running = b
	}

	var a meui.Animatable
	switch obj.Type {
	case "PropertyAnimation", "NumberAnimation":
		pa := &meui.PropertyAnimation{
			Target:   target,
			Property: prop,
			To:       to,
			Duration: animDuration(obj, 250),
			Easing:   animEasing(obj),
		}
		if hasFrom {
			pa.From = from
			pa.HasFrom = true
		}
		if v, ok := animPropFloat(obj, "loops"); ok {
			pa.Loops = int(v)
		}
		a = pa
	case "ColorAnimation":
		ca := &meui.ColorAnimation{
			Target:   target,
			Property: prop,
			To:       parseColor(mustString(obj, "to")),
			Duration: animDuration(obj, 250),
			Easing:   animEasing(obj),
		}
		if s, ok := animPropString(obj, "to"); ok {
			ca.To = parseColor(s)
		}
		a = ca
	case "PauseAnimation":
		a = &meui.PauseAnimation{Duration: animDuration(obj, 250)}
	case "SequentialAnimation", "ParallelAnimation":
		var kids []meui.Animatable
		for _, ch := range obj.Children {
			if k := buildAnimationObject(ch, reg, parent); k != nil {
				kids = append(kids, k)
			}
		}
		if obj.Type == "SequentialAnimation" {
			a = &meui.SequentialAnimation{Animations: kids}
		} else {
			a = &meui.ParallelAnimation{Animations: kids}
		}
	}
	if a != nil && running {
		a.Start()
	}
	return a
}

func animPropBool(obj *Object, name string) (bool, bool) {
	for _, p := range obj.Properties {
		if p.Name == name {
			if b, ok := p.Value.(bool); ok {
				return b, true
			}
		}
	}
	return false, false
}

func mustString(obj *Object, name string) string {
	s, _ := animPropString(obj, name)
	return s
}

// behaviorFor extracts `Behavior on <prop> { ... }` children of a widget
// object into meui.Behaviors attached to the built widget via a
// behaviorsHost holder. The loader wraps the widget's Behaviors() by
// registering the behavior on a small adapter stored in the registry
// under the widget id; Go code reads them with view.BehaviorsOf.
type behaviorAttach struct {
	list []*meui.Behavior
}

// attachBehavior records b on host widget w (creating the holder lazily
// in the package-level map keyed by widget pointer identity).
func attachBehavior(w meui.Widget, b *meui.Behavior) {
	if w == nil || b == nil {
		return
	}
	behaviorRegistry.Store(w, append(BehaviorsOf(w), b))
}

var behaviorRegistry sync.Map // Widget -> []*meui.Behavior

// BehaviorsOf returns the QML behaviors attached to w.
func BehaviorsOf(w meui.Widget) []*meui.Behavior {
	if v, ok := behaviorRegistry.Load(w); ok {
		if l, ok := v.([]*meui.Behavior); ok {
			return l
		}
	}
	return nil
}

// attachQMLBehavior parses `Behavior on <prop> { NumberAnimation {...} }`
// (child.Type is "Behavior" with the property encoded in the type name
// by the parser's dotted handling, or a `property:` field) and attaches
// it to the parent widget.
func attachQMLBehavior(host meui.Widget, obj *Object, reg *BoundWidgetRegistry) {
	prop := ""
	if strings.HasPrefix(obj.Type, "Behavior on ") {
		prop = strings.TrimSpace(obj.Type[len("Behavior on "):])
	}
	if prop == "" {
		if v, ok := animPropString(obj, "property"); ok {
			prop = v
		}
	}
	if prop == "" {
		for _, pr := range obj.Properties {
			if strings.HasPrefix(pr.Name, "on ") || strings.HasPrefix(pr.Name, "Behavior on") {
				prop = strings.TrimSpace(strings.TrimPrefix(pr.Name, "Behavior on"))
				prop = strings.TrimSpace(strings.TrimPrefix(prop, "on "))
				break
			}
		}
	}
	if prop == "" {
		prop = "opacity"
	}
	b := &meui.Behavior{Property: prop, Duration: 250 * time.Millisecond, Easing: theme.EaseStandard}
	for _, ch := range obj.Children {
		if f, ok := animPropFloat(ch, "duration"); ok && f > 0 {
			b.Duration = time.Duration(f * float32(time.Millisecond))
		}
		b.Easing = animEasing(ch)
	}
	attachBehavior(host, b)
}

// ApplyQMLState applies a named State from a parsed scene by applying its
// PropertyChanges through meui.ApplyState. States are collected at parse
// time into stateRegistry keyed by state name; transitions (qt Transition
// objects) are applied when tr != nil.
func ApplyQMLState(name string, tr *meui.Transition) {
	st := statesByName[name]
	if st == nil {
		return
	}
	meui.ApplyState(st, tr)
}

var statesByName = map[string]*meui.State{}

// RegisterQMLState records a parsed State object (called by the loader
// for State children of a widget). PropertyChanges children carry
// target/property/value triples.
func RegisterQMLState(obj *Object, reg *BoundWidgetRegistry) {
	name, _ := animPropString(obj, "name")
	st := &meui.State{Name: name}
	for _, ch := range obj.Children {
		target := resolveAnimTarget(ch, reg, nil)
		for _, pr := range ch.Properties {
			if pr.Name == "target" {
				continue
			}
			if f, ok := toFloat32(pr.Value); ok && target != nil {
				st.Changes = append(st.Changes, meui.StateChange{Target: target, Property: pr.Name, Value: f})
			}
		}
	}
	if name != "" {
		statesByName[name] = st
	}
}
