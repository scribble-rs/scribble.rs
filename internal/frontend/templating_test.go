package frontend

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/scribble-rs/scribble.rs/internal/api"
	"github.com/scribble-rs/scribble.rs/internal/config"
	"github.com/scribble-rs/scribble.rs/internal/translations"
	"github.com/stretchr/testify/require"
)

func Test_templateLobbyPage(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		acceptLanguage string
		wantLocale     string
	}{
		{"de-DE", "de"},
		{"en-US", "en"},
		{"", "en-us"},
	} {
		request := httptest.NewRequest("GET", "/", nil)
		request.Header.Set("Accept-Language", tc.acceptLanguage)
		translation, locale := determineTranslation(request)
		var buffer bytes.Buffer
		err := pageTemplates.ExecuteTemplate(&buffer, "lobby-page", &lobbyPageData{
			BasePageConfig: &BasePageConfig{
				checksums: make(map[string]string),
			},
			LobbyData: &api.LobbyData{
				SettingBounds: config.Default.LobbySettingBounds,
				GameConstants: api.GameConstantsData,
			},
			Translation: translation,
			Locale:      locale,
		})
		require.NoError(t, err)
		require.Contains(t, buffer.String(), `<html lang="`+tc.wantLocale+`">`)
	}
}

func Test_templateErrorPage(t *testing.T) {
	t.Parallel()

	var buffer bytes.Buffer
	err := pageTemplates.ExecuteTemplate(&buffer,
		"error-page", &errorPageData{
			BasePageConfig: &BasePageConfig{},
			ErrorMessage:   "KEK",
			Translation:    translations.DefaultTranslation,
			Locale:         "en-US",
		})
	if err != nil {
		t.Errorf("Error templating: %s", err)
	}
}

func Test_templateIndexPage(t *testing.T) {
	t.Parallel()

	handler, err := NewHandler(&config.Config{})
	require.NoError(t, err)
	createPageData := handler.createDefaultIndexPageData()
	createPageData.Translation = translations.DefaultTranslation

	var buffer bytes.Buffer
	if err := pageTemplates.ExecuteTemplate(&buffer, "index", createPageData); err != nil {
		t.Errorf("Error templating: %s", err)
	}
}
