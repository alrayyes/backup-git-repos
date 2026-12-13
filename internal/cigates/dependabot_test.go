package cigates_test

import (
	"os"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const gate = "github.event.pull_request.user.login == 'dependabot[bot]' && " +
	"github.event.pull_request.head.repo.full_name == github.repository"

func readWorkflow(t *testing.T, file string) (string, map[string]any) {
	t.Helper()

	raw, err := os.ReadFile("../../.github/workflows/" + file)
	require.NoError(t, err)

	var workflow map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &workflow))

	return string(raw), workflow
}

func asMap(t *testing.T, v any) map[string]any {
	t.Helper()

	m, ok := v.(map[string]any)
	require.True(t, ok, "not a mapping: %v", v)

	return m
}

// pull_request_target reads the Actions secrets, so no second copy of the token
// is needed in the Dependabot store. It also runs with those secrets on a pull
// request, so only Dependabot's own branches get in.
func TestDependabotWorkflowsReadActionsSecretsSafely(t *testing.T) {
	t.Parallel()

	for file, first := range map[string]string{"dependabot-auto-merge.yml": "auto-merge", "nix-vendorhash.yml": "build"} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()

			raw, workflow := readWorkflow(t, file)
			on := asMap(t, workflow["on"])
			assert.Contains(t, on, "pull_request_target")
			assert.NotContains(t, on, "pull_request")

			condition, ok := asMap(t, asMap(t, workflow["jobs"])[first])["if"].(string)
			require.True(t, ok)
			assert.Equal(t, gate, strings.TrimSpace(condition))
			assert.NotContains(t, raw, "github.actor ==")
		})
	}
}

// The build runs the pull request's code, so it gets its own runner with no
// secret on it, and the token never sits in a URL or on a command line.
func TestVendorHashTokenStaysAwayFromTheBuild(t *testing.T) {
	t.Parallel()

	raw, workflow := readWorkflow(t, "nix-vendorhash.yml")
	build, err := yaml.Marshal(asMap(t, workflow["jobs"])["build"])
	require.NoError(t, err)

	assert.NotContains(t, string(build), "secrets.")
	assert.NotContains(t, string(build), "github.token")
	assert.NotContains(t, raw, "x-access-token:${")
	assert.Equal(t,
		strings.Count(raw, "uses: actions/checkout@"),
		strings.Count(raw, "persist-credentials: false"))
}
