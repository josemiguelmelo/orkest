package runtime

import (
	"encoding/json"
	"errors"
)

// CodexAuthJSON is a workspace secret consumed by the platform executor.
const CodexAuthJSON = "CODEX_AUTH_JSON"

func ValidateCodexAuthJSON(value string) error {
	var auth struct {
		Mode   string `json:"auth_mode"`
		Tokens struct {
			Access  string `json:"access_token"`
			Refresh string `json:"refresh_token"`
			Account string `json:"account_id"`
		} `json:"tokens"`
	}
	if len(value) > 65536 || json.Unmarshal([]byte(value), &auth) != nil ||
		auth.Mode != "chatgpt" || auth.Tokens.Access == "" || auth.Tokens.Refresh == "" || auth.Tokens.Account == "" {
		return errors.New("expected a Codex auth.json containing a ChatGPT login")
	}
	return nil
}
