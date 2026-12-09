package goatcounter_test

import (
	"html/template"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	goatcounter "github.com/jeffersongoncalves/laravel-go-goatcounter"
)

func equal(t *testing.T, got template.HTML, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func withCode(code string) goatcounter.Settings {
	return goatcounter.Settings{Code: new(code)}
}

func TestRendersTheScriptForAValidCode(t *testing.T) {
	equal(t, goatcounter.Script(withCode("my-site"), "n"), `<script nonce="n" data-goatcounter="https://my-site.goatcounter.com/count" async src="//gc.zgo.at/count.js"></script>`)
}

func TestRendersNothingWithoutAValidCode(t *testing.T) {
	equal(t, goatcounter.Script(goatcounter.Settings{}, ""), "")
	equal(t, goatcounter.Script(withCode("evil.com/x"), ""), "")
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := goatcounter.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, "")

	configured := withCode("my-site")
	if err := settings.Save(ctx, configured); err != nil {
		t.Fatal(err)
	}
	html, err = goatcounter.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, string(goatcounter.Script(configured, "n")))
	if html == "" {
		t.Fatal("nothing rendered")
	}
}
