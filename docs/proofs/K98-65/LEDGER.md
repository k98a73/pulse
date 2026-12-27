# Approximation ledger: rules.SlackWebhookURL.Validate (wp)

| construct | Go (rules/slack_webhook_url.go) | class | notes |
|---|---|---|---|
| url.Parse success | `err == nil` | over | modeled as a Bool `parsed`; the parser itself is not encoded |
| scheme | `target.Scheme == "https"` | exact | string equality |
| user info | `target.User == nil` | over | modeled as `hasUser`; the URL's userinfo is not decomposed |
| host | `target.Host == "hooks.slack.com"` | over | Go's Host includes any port; a port is not modeled, so `hooks.slack.com:443` is not in the model's domain |
| path prefix | `strings.HasPrefix(target.Path, "/services/")` | exact | modeled as `take` on the char list. Go's Path is post-parse; no `..` normalization is modeled |
| evaluation | `&&` short-circuit | exact | the Lean conjunction has no side effects, so the order does not change the result |

Caveat: the proof is over the Lean model. It does not prove the Go function. The `url.Parse` and port/path normalization rows are the open gaps.
