package agentctl

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/josemiguelmelo/orkest/internal/adapters/executors/engine"
	runtimecatalog "github.com/josemiguelmelo/orkest/internal/contracts/runtimecatalog"
	"github.com/josemiguelmelo/orkest/internal/platform/taskstorage"
	"github.com/josemiguelmelo/orkest/internal/server/orchestration/model"
)

const (
	sharedCodexAuthEnvironment = "ORKEST_CODEX_SHARED_AUTH_FILE"
	sharedCodexAuthMount       = "/run/orkest/codex-login"
)

func (e *AgentCtlExecutor) sharedCodexLogin(ctx context.Context, run model.RunConfig, workload *engine.Workload) (*engine.StorageAttachment, error) {
	seed, configured := run.Environment[runtimecatalog.CodexAuthJSON]
	if run.Runtime != runtimecatalog.Codex || !configured {
		return nil, nil
	}
	if err := runtimecatalog.ValidateCodexAuthJSON(seed); err != nil {
		return nil, err
	}
	if e.config.codexAuthExplicit {
		return nil, errors.New("remove the executor Codex login configuration to use the workspace ChatGPT login")
	}
	for _, name := range []string{"OPENAI_API_KEY", "CODEX_API_KEY"} {
		if run.Environment[name] != "" || workload.Environment[name] != "" {
			return nil, errors.New("choose either an API key or a ChatGPT login for Codex")
		}
	}
	identity := taskstorage.Identity(run.OrganizationID, run.WorkspaceID, "codex-login")
	// New uploads receive independent storage. Existing sessions retain their binding.
	const rootSubpath = "codex-credentials"
	generation := fmt.Sprintf("login-%x", sha256.Sum256([]byte(seed)))
	subpath := filepath.ToSlash(filepath.Join(rootSubpath, generation))
	bindings, err := e.engine.ResolveStorage(ctx, engine.StorageRequest{Owner: run.RunID, Generation: run.RunID, Bindings: []engine.StorageBindingRequest{
		{Name: "codex-login", StorageID: identity, Subpath: rootSubpath, Durable: true, Create: !run.RestoreSession, PlatformIO: true},
	}})
	if err != nil {
		return nil, fmt.Errorf("resolve shared Codex login storage: %w", err)
	}
	if len(bindings) != 1 || bindings[0].HostPath == "" {
		return nil, errors.New("shared Codex login storage is unavailable")
	}
	loginDirectory := filepath.Join(bindings[0].HostPath, generation)
	file := filepath.Join(loginDirectory, "auth.json")
	if !run.RestoreSession {
		if err := seedCodexLogin(loginDirectory, seed); err != nil {
			return nil, fmt.Errorf("initialize shared Codex login: %w", err)
		}
	}
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("shared Codex login is unavailable; reconnect the workspace login")
	}
	if workload.Mode == engine.ExecutionModeNative {
		workload.Environment[sharedCodexAuthEnvironment] = file
		return nil, nil
	}
	workload.Environment[sharedCodexAuthEnvironment] = sharedCodexAuthMount + "/auth.json"
	return &engine.StorageAttachment{
		WorkloadID: workload.ID, Binding: "codex-login", StorageID: identity, Subpath: subpath,
		Target: sharedCodexAuthMount, Durable: true, PlatformIO: true,
	}, nil
}

// Publish the login directory once. A missing file in an existing directory
// requires reconnecting instead of replaying the old seed.
func seedCodexLogin(target, seed string) error {
	if _, err := os.Lstat(target); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	staging, err := os.MkdirTemp(filepath.Dir(target), ".login-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(staging) }()
	file, err := os.OpenFile(filepath.Join(staging, "auth.json"), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(seed)
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return err
	}
	if err := os.Rename(staging, target); err != nil {
		if info, statErr := os.Lstat(target); statErr != nil || !info.IsDir() {
			return err
		}
	}
	return nil
}
