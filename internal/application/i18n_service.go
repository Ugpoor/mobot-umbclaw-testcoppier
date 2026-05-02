package application

import (
	"github.com/openclaw/mobot/internal/domain"
	"github.com/openclaw/mobot/internal/i18n"
)

type I18nService struct {
	defaultLang string
}

func NewI18nService() *I18nService {
	return &I18nService{
		defaultLang: i18n.GetLanguage(),
	}
}

func (s *I18nService) GetText(key string, lang string, params ...interface{}) string {
	if lang == "" {
		lang = s.defaultLang
	}
	return i18n.GetText(key, lang, params...)
}

func (s *I18nService) AddLanguage(lang string, translations map[string]string) error {
	return i18n.AddLanguagePack(lang, lang, translations)
}

func (s *I18nService) ListLanguages() ([]string, error) {
	return i18n.ListLanguages(), nil
}

func (s *I18nService) SetDefaultLanguage(lang string) {
	i18n.SetLanguage(lang)
}

func (s *I18nService) GetDefaultLanguage() string {
	return i18n.GetLanguage()
}

var _ domain.I18nService = (*I18nService)(nil)