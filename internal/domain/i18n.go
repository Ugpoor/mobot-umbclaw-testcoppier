package domain

// Translation 翻译实体
type Translation struct {
	Key     string            `json:"key"`
	Default string            `json:"default"`
	Trans   map[string]string `json:"trans"`
}

// I18nRepository 国际化存储接口
type I18nRepository interface {
	LoadTranslations(lang string) (map[string]string, error)
	AddTranslation(translation *Translation) error
	GetTranslation(key, lang string) (string, error)
	ListLanguages() ([]string, error)
}

// I18nService 国际化服务接口
type I18nService interface {
	GetText(key string, lang string, params ...interface{}) string
	AddLanguage(lang string, translations map[string]string) error
	ListLanguages() ([]string, error)
	SetDefaultLanguage(lang string)
	GetDefaultLanguage() string
}
