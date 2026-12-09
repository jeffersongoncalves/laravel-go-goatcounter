// Package goatcounter renders the GoatCounter script for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same goatcounter group as the PHP package.
// [Render] returns the HTML for your layout, [Script] renders given settings.
package goatcounter

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the goatcounter settings group.
type Settings struct {
	// Code is the GoatCounter code (<code>.goatcounter.com). Anything else = no script.
	Code *string `json:"code"`
}

// Group is the settings group, the same as the PHP package's.
func (Settings) Group() string { return "goatcounter" }

// IsConfigured reports whether the code is letters, digits and dashes.
func (s Settings) IsConfigured() bool {
	code := deref(s.Code)
	return code != "" && strings.Trim(code, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-") == ""
}

// Script returns the GoatCounter <script>, or "" without a valid code.
// nonce is the CSP nonce, "" for none.
func Script(s Settings, nonce string) template.HTML {
	if !s.IsConfigured() {
		return ""
	}
	return template.HTML(fmt.Sprintf(`<script%s data-goatcounter="https://%s.goatcounter.com/count" async src="//gc.zgo.at/count.js"></script>`, nonceAttribute(nonce), *s.Code))
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce], set by
// e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes, like Blade's {{ }}.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
