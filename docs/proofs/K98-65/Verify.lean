/-! ## Encoding

Model of `rules.SlackWebhookURL.Validate` (rules/slack_webhook_url.go).
`parsed` abstracts `url.Parse` succeeding (err == nil). `hasUser` abstracts `target.User != nil`.
The path test models `strings.HasPrefix(target.Path, "/services/")` over the character list.
The Go code evaluates the same conjunction. -/

def servicesPrefix : List Char := "/services/".toList

def acceptsSlackWebhook (parsed : Bool) (scheme host path : String) (hasUser : Bool) : Bool :=
  parsed && scheme == "https" && !hasUser && host == "hooks.slack.com" && (path.toList.take servicesPrefix.length == servicesPrefix)

/-! ## Specification

Accept exactly when the URL parses, is https, has no user info, has host hooks.slack.com,
and its path begins with /services/. -/

def specSlackWebhook (parsed : Bool) (scheme host path : String) (hasUser : Bool) : Prop :=
  parsed = true ∧ scheme = "https" ∧ hasUser = false ∧ host = "hooks.slack.com" ∧ path.toList.take servicesPrefix.length = servicesPrefix

/-! ## Proof -/

theorem accepts_iff_spec (parsed : Bool) (scheme host path : String) (hasUser : Bool) :
    acceptsSlackWebhook parsed scheme host path hasUser = true ↔ specSlackWebhook parsed scheme host path hasUser := by
  unfold acceptsSlackWebhook specSlackWebhook
  simp [Bool.and_eq_true, beq_iff_eq, and_assoc]

example : acceptsSlackWebhook true "https" "hooks.slack.com" "/services/T000/B000/xyz" false = true := by decide
example : acceptsSlackWebhook true "https" "hooks.slack.com" "/services/T000/B000/xyz" true = false := by decide
example : acceptsSlackWebhook true "http" "hooks.slack.com" "/services/T000/B000/xyz" false = false := by decide
example : acceptsSlackWebhook true "https" "example.com" "/services/T000/B000/xyz" false = false := by decide
example : acceptsSlackWebhook true "https" "hooks.slack.com" "/api/chat.postMessage" false = false := by decide
example : acceptsSlackWebhook false "https" "hooks.slack.com" "/services/T000/B000/xyz" false = false := by decide
