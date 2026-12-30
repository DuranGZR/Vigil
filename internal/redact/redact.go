package redact

import "regexp"

const placeholder = "[REDACTED]"

var (
	// Order matters: more specific multi-line / structured patterns run before generic key-value rules.
	pemBlockRe = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`)
	authHdrRe  = regexp.MustCompile(`(?i)\b(Bearer|Basic)\s+[A-Za-z0-9._~+/=-]+`)
	jwtRe      = regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`)
	googleKey  = regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}\b`)
	skKey      = regexp.MustCompile(`\bsk-(?:proj-|ant-)?[0-9A-Za-z_-]{16,}\b`)
	githubTok  = regexp.MustCompile(`\bgh[pousr]_[0-9A-Za-z_]{20,}\b`)
	urlCredRe  = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^/\s:@]+):([^/\s@]+)@`)
	kvSecretRe = regexp.MustCompile(`(?i)((?:["']?(?:api[_-]?key|secret(?:[_-]?key)?|password|passwd|access[_-]?token|refresh[_-]?token|auth[_-]?token|client[_-]?secret|private[_-]?key|token)["']?)\s*[:=]\s*)(?:(\[REDACTED\])|["']([^"'\r\n]+)["']|([^\s"',;}\]]+))`)
)

// Scrub replaces recognized secrets, credentials, tokens, and private keys with [REDACTED].
func Scrub(input string) string {
	if input == "" {
		return ""
	}
	out := pemBlockRe.ReplaceAllString(input, placeholder)
	out = authHdrRe.ReplaceAllString(out, "$1 "+placeholder)
	out = jwtRe.ReplaceAllString(out, placeholder)
	out = googleKey.ReplaceAllString(out, placeholder)
	out = skKey.ReplaceAllString(out, placeholder)
	out = githubTok.ReplaceAllString(out, placeholder)
	out = urlCredRe.ReplaceAllString(out, "$1:"+placeholder+"@")
	out = kvSecretRe.ReplaceAllStringFunc(out, func(match string) string {
		sub := kvSecretRe.FindStringSubmatchIndex(match)
		if len(sub) < 8 {
			return match
		}
		// Leave already-redacted placeholders intact so we never emit [REDACTED]].
		if sub[4] >= 0 {
			return match
		}
		prefix := match[sub[2]:sub[3]]
		// Preserve surrounding quotes when redacting a quoted value.
		if sub[6] >= 0 {
			quote := match[sub[6]-1 : sub[6]]
			return prefix + quote + placeholder + quote
		}
		return prefix + placeholder
	})
	return out
}
