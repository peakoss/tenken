package laravel

import (
	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/laravelrules"
)

// ModelRules is the chain of rules that [Models] starts.
type ModelRules struct{ tenken.PackageRules }

// Models starts a chain of rules about the models in the packages under models.
func Models() ModelRules { return ModelRules{part("models", "./models/...")} }

// SecretWords are the words in the name of a column that make it a secret.
var SecretWords = []string{"password", "secret", "token"}

// NoExposedSecrets adds models/no-exposed-secrets: a column of a model that
// holds a secret is tagged json:"-", so no page and no JSON response that
// holds the model sends it. A secret is a column with one of the words in its
// name, [SecretWords] when none are given, and every crypt.Encrypted field,
// which fails the response it is part of.
func (m ModelRules) NoExposedSecrets(words ...string) ModelRules {
	if len(words) == 0 {
		words = SecretWords
	}

	return ModelRules{addPart(m.PackageRules, laravelrules.ModelsNoExposedSecrets(words))}
}

// NoUpwardImports adds models/no-upward-imports: the models import none of
// the packages that use them, such as handlers, actions and jobs, and none of
// the HTTP packages of the framework.
func (m ModelRules) NoUpwardImports() ModelRules {
	return ModelRules{addPart(m.PackageRules, laravelrules.ModelsNoUpwardImports())}
}

// All adds every built-in rule of the chain.
func (m ModelRules) All() ModelRules {
	return ModelRules{withPart(m.PackageRules, Models().NoExposedSecrets().NoUpwardImports().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (m ModelRules) Hint(hint string) ModelRules {
	return ModelRules{m.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (m ModelRules) Except(patterns ...string) ModelRules {
	return ModelRules{m.PackageRules.Except(patterns...)}
}
