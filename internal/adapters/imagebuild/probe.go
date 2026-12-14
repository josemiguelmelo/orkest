package imagebuild

import (
	"fmt"
	"slices"
	"strings"

	coreruntime "github.com/josemiguelmelo/orkest/internal/contracts/runtimecatalog"
)

func RuntimeProbe(runtime coreruntime.Runtime, version string) string {
	if runtime == coreruntime.OpenCode {
		return "test \"$(opencode --version)\" = '" + version + "'"
	}
	if runtime == coreruntime.ClaudeCode {
		return "test \"$(claude-agent-acp --version)\" = '" + version + "'"
	}
	if runtime == coreruntime.GitHubCopilot {
		return "test \"$(copilot --version | head -n 1)\" = 'GitHub Copilot CLI " + version + ".'"
	}
	if runtime == coreruntime.Kiro {
		return "kiro-cli --version | grep -F '" + version + "'"
	}
	return "test \"$(codex-acp --version)\" = '@agentclientprotocol/codex-acp " + version + "'"
}

func PrebuiltProbe() string {
	var script strings.Builder
	script.WriteString("/usr/local/bin/agentctl -help >/dev/null 2>&1 && test -w /workspace && test -w /agentctl-state || exit 1\n")
	for _, provider := range coreruntime.Providers() {
		fmt.Fprintf(&script, "if (%s) >/dev/null 2>&1; then echo '%s'; fi\n", RuntimeProbe(provider.Runtime(), provider.Version()), provider.Runtime())
	}
	return script.String()
}

func DetectedRuntimes(output string) []string {
	detected := strings.Fields(output)
	var runtimes []string
	for _, provider := range coreruntime.Providers() {
		if slices.Contains(detected, string(provider.Runtime())) {
			runtimes = append(runtimes, string(provider.Runtime()))
		}
	}
	return runtimes
}
