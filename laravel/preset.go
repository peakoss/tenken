package laravel

import (
	"go.peakoss.com/tenken"
)

// Essentials returns the rules for every Laravel Go application, with the
// conventions of the docs.
func Essentials() tenken.Preset {
	return tenken.Preset{}.With(
		Migrations().NoMisorderedMigrations().NoUnregisteredMigrations(),
		Database().All(),
		Models().NoExposedSecrets(),
		Handlers().NoMassAssignment(),
		Forms().NoUnboundedStrings().NoUnboundedNumbers(),
		Policies().OnlyAbilities(),
		Jobs().NoUnregisteredJobs(),
		Listeners().NoUnregisteredListeners(),
		Commands().NoUnregisteredCommands(),
		Routes().NoUnknownNames(),
		Inertia().All(),
		Views().All(),
	)
}

// Security returns the rules about authorization, input, secrets and
// cryptography. It holds tenken.Security.
func Security() tenken.Preset {
	return tenken.Preset{}.With(
		Handlers().NoUnauthorizedChanges().NoValidationBeforeAuthorization().NoMassAssignment().NoUnvalidatedInput(),
		Forms().NoUnboundedStrings().NoUnboundedNumbers(),
		Models().NoExposedSecrets(),
		tenken.Security(),
		noMathRand(),
	)
}

// Strict returns the rules for Laravel Go applications with strict
// conventions, such as no column defaults, and is the preset to start with. It
// holds [Essentials], [Security] and tenken.Strict, and every rule of this
// package but those of [ActionPattern].
func Strict() tenken.Preset {
	return tenken.Preset{}.With(
		Migrations().All(),
		Database().All(),
		Models().All(),
		Handlers().All(),
		Forms().All(),
		Policies().All(),
		Events().All(),
		Jobs().All(),
		Listeners().All(),
		Commands().All(),
		Routes().All(),
		Inertia().All(),
		Views().All(),
		Bootstrap().All(),
		Factories().All(),
		Env().All(),
		tenken.Strict(),
		App().All(),
		noMathRand(),
	).Without(
		Handlers().NoMultipleActions().NoSideEffects(),
	)
}

// ActionPattern returns the rules of the action pattern, which the
// documentation does not ask for: every change of state is a plain function of
// the actions package, such as actions.PublishPost, and a handler calls one of
// them and changes nothing itself. Add it to Strict.
func ActionPattern() tenken.Preset {
	return tenken.Preset{}.With(
		Actions().All(),
		Handlers().NoMultipleActions().NoSideEffects(),
	)
}

// noMathRand is app/no-math-rand outside database, where the factories and
// seeders make up data.
func noMathRand() tenken.Rule {
	return tenken.App().NoMathRand().Rules()[0].Except("./database/...")
}
