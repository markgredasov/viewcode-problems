package commondto

import (
	errs "github.com/markgredasov/viewcode-platform/errors"
	"github.com/markgredasov/viewcode-problems/internal/domain"
	commonv1 "github.com/markgredasov/viewcode-problems/pkg/api/v1/common"
)

var (
	languageProtoToDomain map[commonv1.Language]domain.Language = map[commonv1.Language]domain.Language{
		commonv1.Language_LANGUAGE_GO:         domain.LanguageGo,
		commonv1.Language_LANGUAGE_PYTHON:     domain.LanguagePython,
		commonv1.Language_LANGUAGE_JAVA:       domain.LanguageJava,
		commonv1.Language_LANGUAGE_CPP:        domain.LanguageCpp,
		commonv1.Language_LANGUAGE_JAVASCRIPT: domain.LanguageJavaScript,
		commonv1.Language_LANGUAGE_TYPESCRIPT: domain.LanguageTypeScript,
		commonv1.Language_LANGUAGE_CSHARP:     domain.LanguageCSharp,
		commonv1.Language_LANGUAGE_KOTLIN:     domain.LanguageKotlin,
		commonv1.Language_LANGUAGE_SWIFT:      domain.LanguageSwift,
		commonv1.Language_LANGUAGE_RUST:       domain.LanguageRust,
	}

	languageDomainToProto map[domain.Language]commonv1.Language = map[domain.Language]commonv1.Language{
		domain.LanguageGo:         commonv1.Language_LANGUAGE_GO,
		domain.LanguagePython:     commonv1.Language_LANGUAGE_PYTHON,
		domain.LanguageJava:       commonv1.Language_LANGUAGE_JAVA,
		domain.LanguageCpp:        commonv1.Language_LANGUAGE_CPP,
		domain.LanguageJavaScript: commonv1.Language_LANGUAGE_JAVASCRIPT,
		domain.LanguageTypeScript: commonv1.Language_LANGUAGE_TYPESCRIPT,
		domain.LanguageCSharp:     commonv1.Language_LANGUAGE_CSHARP,
		domain.LanguageKotlin:     commonv1.Language_LANGUAGE_KOTLIN,
		domain.LanguageSwift:      commonv1.Language_LANGUAGE_SWIFT,
		domain.LanguageRust:       commonv1.Language_LANGUAGE_RUST,
	}
)

func ToProtoLanguage(l domain.Language) (commonv1.Language, error) {
	if l == "" {
		return commonv1.Language(0), nil
	}
	language, ok := languageDomainToProto[l]
	if !ok {
		return commonv1.Language_LANGUAGE_UNSPECIFIED, errs.Validation("cast language to proto type")
	}
	return language, nil
}

func ToProtoLanguages(ls []domain.Language) ([]commonv1.Language, error) {
	languages := make([]commonv1.Language, len(ls))
	for i, l := range ls {
		language, err := ToProtoLanguage(l)
		if err != nil {
			return []commonv1.Language{}, err
		}
		languages[i] = language
	}
	return languages, nil
}

func FromProtoLanguage(l commonv1.Language) (domain.Language, error) {
	language, ok := languageProtoToDomain[l]
	if !ok {
		return domain.Language(""), errs.Validation("cast language to proto type")
	}
	return language, nil
}
