# Upgrading

This page lists, newest first, each change of httpserver that asks you to make an edit, and the edit. A section is named by its change, not by a release.

## FailureLimiter.Decide takes the request's context

`Decide(client, failure)` is `Decide(ctx, client, failure)`. In an app that sets `Site.SignIn`, wrong keys that came by a name without a dot, which nobody has entered, are [counted apart](trust-checks.md#failed-authentication-limits), and the context tells which they are.

1. Pass `r.Context()` first. `Middleware` does it for you, and `MarkGood` is as before.
2. If your app counts wrong keys by address without `FailureLimiter`, count those apart for which `ByNameWithoutDot(r.Context())` is true.

## Two conditions tell how visitors come in

`Ports.Conditions` can hold `proxy_not_named`, a warning, and `open_to_strangers`, a problem. [What only a visit shows](listener.md#what-only-a-visit-shows) explains both. An app that uses the pieces without `OpenPorts` gets neither, but `ConditionCodes` lists them.

1. Give both codes their words on your page, as for every other code.
2. If your app can be without a sign-in, such as before a password is set, set `Site.NoSignIn` to a function that says whether it is now. An app that always asks sets nothing.

## Behind a proxy only the settings name the app's own page

This concerns a browser that does not send `Sec-Fetch-Site`, such as Safari before 16.4, behind a proxy that you have entered as trusted or that sends a header such as `X-Forwarded-For`. There a write passes only from a page whose address stands in `PortSettings.PublicURLs` or `Aliases`, with its port. Until now an address that nobody had entered could pass too, and so could another service at the same host name.

1. If somebody gets 403 `cross_origin_refused`, enter the address that the answer names in the app's settings.
2. `Ports.Check` answers `LosesName` for a person whose own save would end this. An app that asks it before a save has nothing to do.

## The lines of Go's own server have a name

What `net/http` writes about a connection was the message of the line, such as `http: TLS handshake error from 192.0.2.7:5000: reason of 3 bytes (redacted)`. The message is `httpserver.net_http.complained` now, and that text stands in the field `error`.

1. If an alert or a log query of yours looks for `http: Accept error` or `http: TLS handshake error` at the start of `msg`, look for it in `error`.

## httpserver has a new name

`github.com/cplieger/go/httpserver` is `github.com/escarcelle/trial-lib/web/httpserver` now. [The new names](../../../docs/moved.md) has the steps, and the names of all the others.

If your version is older than the last one under the old name, take [the steps up to there](https://github.com/escarcelle/lib/blob/a72f792bddb27988ce8ff6ed86ccd89e9d895a0c/httpserver/docs/migrating.md) first.
