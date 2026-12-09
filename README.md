![Laravel Go GoatCounter](banners/laravel-go-goatcounter.png)

# Laravel Go GoatCounter

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-goatcounter?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-goatcounter/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-goatcounter/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-goatcounter/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-goatcounter?style=flat-square)](LICENSE.md)

[GoatCounter script](https://www.goatcounter.com) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-goatcounter](https://github.com/jeffersongoncalves/laravel-goatcounter). The settings live in the same `settings` rows (group `goatcounter`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-goatcounter
```

Register the settings package (it creates the `settings` table):

```go
import (
	settings "github.com/jeffersongoncalves/laravel-go-settings"
	goatcounter "github.com/jeffersongoncalves/laravel-go-goatcounter"
)

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
err := settings.Save(r, goatcounter.Settings{Code: new("my-site")})

// in your layout's <head>; "" without a valid code
head, err := goatcounter.Render(r)
```

`Render` returns a `template.HTML` and adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `goatcounter.Script(settings, nonce)` renders from given settings (`nonce` `""` for none).

## Settings

`Settings`, json names = row names:

| Setting | Default | Meaning |
|---|---|---|
| `code` | `nil` | GoatCounter code (`<code>.goatcounter.com`): letters, digits and dashes. Anything else renders nothing. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

The PHP package renders nothing when the settings can't be read; `Render` returns the `error` instead.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
