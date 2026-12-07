package services

import (
	"regexp"
	"strings"

	"nexus-orchestrator/internal/core/domain"
)

// redactedMark replaces a credential in text that leaves the daemon.
const redactedMark = "****"

// minKnownSecret is the shortest stored key that is replaced by value; shorter ones are too likely to be
// ordinary words to be searched for in text.
const minKnownSecret = 8

// secretPatterns find credentials by shape. Each keeps the part before the credential, so the text still
// says what was refused.
var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(bearer|basic|token)(\s+)[A-Za-z0-9._~+/=-]{8,}`),
	regexp.MustCompile(`(?i)([?&](?:api[_-]?key|key|access_token|token|secret)=)[^&\s"']+`),
	regexp.MustCompile(`(?i)("?(?:x-api-key|authorization|api[_-]?key|apikey|secret|password)"?\s*[:=]\s*"?)[^"\s,}]{6,}`),
	regexp.MustCompile(`()\b(?:sk|pk|rk|ghp|gho|xox[abp])[-_][A-Za-z0-9_-]{8,}`),
}

// RedactSecrets removes credentials from text that is about to be logged, stored or shown: the known
// values (stored provider keys) wherever they occur, and anything shaped like a bearer token, an API key in
// a header, a field or a URL, or a vendor key prefix. Upstream error bodies are the usual source, since a
// careless proxy repeats the Authorization header it refused.
func RedactSecrets(text string, known ...string) string {
	for _, k := range known {
		if len(k) >= minKnownSecret {
			text = strings.ReplaceAll(text, k, redactedMark)
		}
	}
	for i, re := range secretPatterns {
		if i == 0 {
			text = re.ReplaceAllString(text, "$1$2"+redactedMark)
			continue
		}
		text = re.ReplaceAllString(text, "${1}"+redactedMark)
	}
	return text
}

// scrubbedError is an error whose text is redacted and whose chain is the original's, so errors.Is and
// errors.As (rate limits, cooldowns) still work.
type scrubbedError struct {
	msg string
	err error
}

// Error returns the redacted text.
func (e *scrubbedError) Error() string { return e.msg }

// Unwrap returns the original error, so errors.Is and errors.As still see through it.
func (e *scrubbedError) Unwrap() error { return e.err }

// ScrubError returns err with credentials removed from its text. A ProviderError in its chain is replaced by a
// copy with its message redacted, so the cooldown reason built from it is safe too, and errors.As still finds it. An error with no
// credential is returned as it is.
func ScrubError(err error, known ...string) error {
	if err == nil {
		return nil
	}
	msg := RedactSecrets(err.Error(), known...)
	if msg == err.Error() {
		return err
	}
	if pe, ok := domain.AsProviderError(err); ok {
		clean := *pe
		clean.Msg = RedactSecrets(pe.Msg, known...)
		return &scrubbedError{msg: msg, err: &clean}
	}
	return &scrubbedError{msg: msg, err: err}
}

// scrub is ScrubError with the stored provider keys as known values.
func (o *OrchestratorService) scrub(err error) error {
	if err == nil {
		return nil
	}
	return ScrubError(err, o.storedKeys()...)
}

// storedKeys lists the API keys of the stored provider configurations.
func (o *OrchestratorService) storedKeys() []string {
	o.mu.Lock()
	repo := o.providerConfigRepo
	o.mu.Unlock()
	if repo == nil {
		return nil
	}
	cfgs, err := repo.ListProviderConfigs(o.dbCtx())
	if err != nil {
		return nil
	}
	keys := make([]string, 0, len(cfgs))
	for _, c := range cfgs {
		if c.APIKey != "" {
			keys = append(keys, c.APIKey)
		}
	}
	return keys
}
