package domain

import (
	"fmt"

	errs "github.com/markgredasov/viewcode-platform/errors"
)

type Language string

const (
	LanguageGo         Language = "go"
	LanguagePython     Language = "py"
	LanguageJava       Language = "java"
	LanguageCpp        Language = "cpp"
	LanguageJavaScript Language = "js"
	LanguageTypeScript Language = "ts"
	LanguageCSharp     Language = "csharp"
	LanguageKotlin     Language = "kotlin"
	LanguageSwift      Language = "swift"
	LanguageRust       Language = "rust"
)

func NewLanguage(l string) (Language, error) {
	language := Language(l)
	if !language.IsValid() {
		msg := fmt.Sprintf("invalid language: %s", l)
		return "", errs.Validation(msg)
	}

	return language, nil
}

func (l Language) String() string {
	return string(l)
}

func (l Language) IsValid() bool {
	switch l {
	case LanguageGo, LanguagePython, LanguageJava, LanguageCpp, LanguageJavaScript,
		LanguageTypeScript, LanguageCSharp, LanguageKotlin, LanguageSwift, LanguageRust:
		return true
	}

	return false
}
