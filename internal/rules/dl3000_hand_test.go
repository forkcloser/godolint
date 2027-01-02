package rules_test

import (
	"testing"

	"github.com/forkcloser/godolint/internal/rule"
	"github.com/forkcloser/godolint/internal/rules"
	"github.com/forkcloser/godolint/internal/testutils"
)

// TestDL3000Hand holds the paths too short to be a drive: one letter, and
// nothing between quotes. Neither is absolute. hadolint's rule reads the
// second character of the first and the first of the second, which neither
// has.
func TestDL3000Hand(t *testing.T) {
	t.Parallel()

	allRules := []rule.Rule{rules.DL3000()}

	for name, dockerfile := range map[string]string{
		"one letter":             `WORKDIR a`,
		"one letter in quotes":   `WORKDIR "a"`,
		"nothing between quotes": `WORKDIR ""`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			violations := testutils.LintDockerfile(dockerfile, allRules)
			testutils.AssertContainsViolation(t, violations, "DL3000")
		})
	}

	t.Run("a drive and nothing after it", func(t *testing.T) {
		t.Parallel()

		violations := testutils.LintDockerfile(`WORKDIR c:`, allRules)
		testutils.AssertNoViolation(t, violations, "DL3000")
	})
}
