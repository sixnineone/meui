package widgets

import (
	"testing"

	"github.com/sixnineone/meui/platform"
)

func TestTextFieldInputTypeDerivation(t *testing.T) {
	tf := NewTextField()
	p := tf.TextInputProps()
	if p.Type != platform.TextInputText {
		t.Fatalf("plain field type=%v, want text", p.Type)
	}
	if p.AutocorrectSet {
		t.Fatal("plain field must leave autocorrect to the platform")
	}

	tf.SetEchoChar('*')
	p = tf.TextInputProps()
	if p.Type != platform.TextInputPassword {
		t.Fatalf("echo field type=%v, want password", p.Type)
	}
	if !p.AutocorrectSet || p.Autocorrect {
		t.Fatalf("password must disable autocorrect: %+v", p)
	}
	if p.Capitalization != platform.CapitalizeNone {
		t.Fatal("password must not autocapitalize")
	}

	tf2 := NewTextField()
	tf2.SetInputTypeName("email")
	p = tf2.TextInputProps()
	if p.Type != platform.TextInputEmail {
		t.Fatalf("email type=%v", p.Type)
	}
	if !p.AutocorrectSet || p.Autocorrect || p.Capitalization != platform.CapitalizeNone {
		t.Fatalf("email props wrong: %+v", p)
	}

	tf3 := NewTextField()
	tf3.SetInputTypeName("bogus-name")
	if got := tf3.TextInputProps().Type; got != platform.TextInputText {
		t.Fatalf("unknown type fell back to %v, want text", got)
	}

	tf4 := NewTextField()
	tf4.SetInputTypeName("password")
	if tf4.EchoChar == 0 {
		t.Fatal("password type must set an echo char")
	}
}

func TestTextAreaInputTypeProps(t *testing.T) {
	ta := NewTextArea()
	p := ta.TextInputProps()
	if p.Type != platform.TextInputMultiline || !p.Multiline {
		t.Fatalf("area default=%+v, want multiline", p)
	}
	ta.SetInputTypeName("phone")
	p = ta.TextInputProps()
	if p.Type != platform.TextInputPhone || !p.Multiline {
		t.Fatalf("phone area=%+v", p)
	}
	if !p.AutocorrectSet || p.Autocorrect {
		t.Fatalf("phone must disable autocorrect: %+v", p)
	}
}

func TestInputTypeNames(t *testing.T) {
	cases := map[string]platform.TextInputType{
		"text":     platform.TextInputText,
		"email":    platform.TextInputEmail,
		"number":   platform.TextInputNumber,
		"password": platform.TextInputPassword,
		"pin":      platform.TextInputPIN,
		"url":      platform.TextInputURL,
		"phone":    platform.TextInputPhone,
		"name":     platform.TextInputName,
	}
	for name, want := range cases {
		got, ok := inputTypeFromName(name)
		if !ok || got != want {
			t.Errorf("%q -> %v (ok=%v), want %v", name, got, ok, want)
		}
	}
}
