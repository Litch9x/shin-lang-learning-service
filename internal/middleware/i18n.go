package middleware

import (
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/gin-gonic/gin"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

const localizerKey = "i18n.localizer"

var supported = []string{"vi", "en", "ja", "zh"}

func NewBundle(dir string) (*i18n.Bundle, error) {
	bundle := i18n.NewBundle(language.Vietnamese)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	for _, lang := range supported {
		if _, err := bundle.LoadMessageFile(filepath.Join(dir, lang+".toml")); err != nil {
			return nil, err
		}
	}
	return bundle, nil
}

func I18n(bundle *i18n.Bundle) gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := c.GetHeader("Accept-Language")
		if lang == "" {
			lang = c.Query("ui")
		}
		if lang == "" {
			lang = "vi"
		}
		loc := i18n.NewLocalizer(bundle, lang, "vi")
		c.Set(localizerKey, loc)
		c.Set("ui_lang", lang)
		c.Next()
	}
}

func T(c *gin.Context, id string) string {
	v, ok := c.Get(localizerKey)
	if !ok {
		return id
	}
	loc := v.(*i18n.Localizer)
	msg, err := loc.Localize(&i18n.LocalizeConfig{MessageID: id})
	if err != nil {
		return id
	}
	return msg
}

func UILang(c *gin.Context) string {
	if v, ok := c.Get("ui_lang"); ok {
		return v.(string)
	}
	return "vi"
}
