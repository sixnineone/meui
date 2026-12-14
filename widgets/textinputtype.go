package widgets

import (
	"strings"

	"github.com/sixnineone/meui/platform"
)

// inputTypeFromName maps a QML/Go keyboard-type name to the platform
// type. The second result reports whether the name was recognised;
// unknown names fall back to plain text.
func inputTypeFromName(name string) (platform.TextInputType, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "text":
		return platform.TextInputText, true
	case "name", "personname":
		return platform.TextInputName, true
	case "email", "emailaddress":
		return platform.TextInputEmail, true
	case "username", "user":
		return platform.TextInputUsername, true
	case "password", "pass":
		return platform.TextInputPassword, true
	case "passwordvisible", "password-visible":
		return platform.TextInputPasswordVisible, true
	case "number", "decimal", "numbersandpunctuation":
		return platform.TextInputNumber, true
	case "pin":
		return platform.TextInputPIN, true
	case "pinvisible", "pin-visible":
		return platform.TextInputPINVisible, true
	case "url", "websearch":
		return platform.TextInputURL, true
	case "phone", "telephone", "phonenumber":
		return platform.TextInputPhone, true
	case "multiline", "multiline-text":
		return platform.TextInputMultiline, true
	}
	return platform.TextInputText, false
}
