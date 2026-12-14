package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/josemiguelmelo/orkest/internal/adapters/runnerclient/agentctlhttp"

	"github.com/josemiguelmelo/orkest/internal/adapters/executors"
	enginecontract "github.com/josemiguelmelo/orkest/internal/adapters/executors/engine"
	kubernetesengine "github.com/josemiguelmelo/orkest/internal/adapters/executors/engine/kubernetes"
	"github.com/josemiguelmelo/orkest/internal/adapters/http/server"
	"github.com/josemiguelmelo/orkest/internal/adapters/imagebuild"
	"github.com/josemiguelmelo/orkest/internal/adapters/imagebuild/buildkit"
	dockerimage "github.com/josemiguelmelo/orkest/internal/adapters/imagebuild/docker"
	kubernetesimage "github.com/josemiguelmelo/orkest/internal/adapters/imagebuild/kubernetes"
	githubprovider "github.com/josemiguelmelo/orkest/internal/adapters/integrations/coderepository/providers/github"
	gitlabprovider "github.com/josemiguelmelo/orkest/internal/adapters/integrations/coderepository/providers/gitlab"
	githubcloud "github.com/josemiguelmelo/orkest/internal/adapters/integrations/taskintegration/providers/githubcloud"
	jiraserver "github.com/josemiguelmelo/orkest/internal/adapters/integrations/taskintegration/providers/jiraserver"
	githubstage "github.com/josemiguelmelo/orkest/internal/adapters/integrations/workflowstageintegration/providers/github"
	appmcp "github.com/josemiguelmelo/orkest/internal/adapters/mcp"
	"github.com/josemiguelmelo/orkest/internal/adapters/postgres"
	coreruntime "github.com/josemiguelmelo/orkest/internal/contracts/runtimecatalog"
	"github.com/josemiguelmelo/orkest/internal/platform/httplog"
	"github.com/josemiguelmelo/orkest/internal/platform/httpserver"
	"github.com/josemiguelmelo/orkest/internal/platform/secretbox"
	"github.com/josemiguelmelo/orkest/internal/server/agent"
	"github.com/josemiguelmelo/orkest/internal/server/agentruntimeprofile"
	"github.com/josemiguelmelo/orkest/internal/server/artifact"
	"github.com/josemiguelmelo/orkest/internal/server/coderepository"
	"github.com/josemiguelmelo/orkest/internal/server/executionprofile"
	"github.com/josemiguelmelo/orkest/internal/server/identity"
	"github.com/josemiguelmelo/orkest/internal/server/mcpserver"
	"github.com/josemiguelmelo/orkest/internal/server/orchestration"
	"github.com/josemiguelmelo/orkest/internal/server/organization"
	"github.com/josemiguelmelo/orkest/internal/server/platformadmin"
	"github.com/josemiguelmelo/orkest/internal/server/scheduledjob"
	"github.com/josemiguelmelo/orkest/internal/server/skill"
	"github.com/josemiguelmelo/orkest/internal/server/task"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
	"github.com/josemiguelmelo/orkest/internal/server/taskeditor"
	"github.com/josemiguelmelo/orkest/internal/server/taskintegration"
	"github.com/josemiguelmelo/orkest/internal/server/workflow"
	workflowautomation "github.com/josemiguelmelo/orkest/internal/server/workflowautomation"
	"github.com/josemiguelmelo/orkest/internal/server/workflowstageintegration"
	"github.com/josemiguelmelo/orkest/internal/server/workspace"
	"github.com/josemiguelmelo/orkest/internal/server/workspaceenv"
	"github.com/josemiguelmelo/orkest/internal/server/workspacemount"
)

func parsePositiveInt64(value string, fallback int64) int64 {
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func parseDuration(value string, fallback time.Duration) time.Duration {
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func kubernetesAgentMCPURL(config kubernetesServerConfiguration) (string, error) {
	namespace := strings.TrimSpace(config.Namespace)
	if namespace == "" {
		return "", fmt.Errorf("ORKEST_KUBERNETES_NAMESPACE is required to derive the worker MCP endpoint")
	}
	service := strings.TrimSpace(config.PlatformServiceName)
	if service == "" {
		service = "orkest"
	}
	if !isDNSLabel(service) || !isDNSLabel(namespace) {
		return "", fmt.Errorf("kubernetes platform service name and namespace must be DNS labels")
	}
	port := int64(8080)
	if value := strings.TrimSpace(config.PlatformServicePort); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed <= 0 || parsed > 65535 {
			return "", fmt.Errorf("ORKEST_KUBERNETES_PLATFORM_SERVICE_PORT must be between 1 and 65535")
		}
		port = parsed
	}
	return fmt.Sprintf("http://%s.%s.svc:%d", service, namespace, port), nil
}

func isDNSLabel(value string) bool {
	if value == "" || len(value) > 63 {
		return false
	}
	valid := func(r rune) bool { return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' }
	for _, r := range value {
		if !valid(r) {
			return false
		}
	}
	first := rune(value[0])
	return (first >= 'a' && first <= 'z' || first >= '0' && first <= '9') && value[len(value)-1] != '-'
}

func platformRuntimeConfiguration(config serverConfiguration, dataRoot string, executorKind executors.Kind, kubernetesExecutor bool, mcpEndpoint string) httpapi.PlatformRuntimeConfiguration {
	images := make(map[string]string, len(coreruntime.Providers()))
	configuredImages := map[coreruntime.Runtime]string{
		coreruntime.OpenCode: config.AgentctlOpencodeImage, coreruntime.ClaudeCode: config.AgentctlClaudeCodeImage,
		coreruntime.Codex: config.AgentctlCodexImage, coreruntime.GitHubCopilot: config.AgentctlGitHubCopilotImage,
		coreruntime.Kiro: config.AgentctlKiroImage,
	}
	for _, provider := range coreruntime.Providers() {
		image := strings.TrimSpace(configuredImages[provider.Runtime()])
		if image == "" {
			image = provider.DefaultImage()
		}
		images[string(provider.Runtime())] = image
	}
	configuration := httpapi.PlatformRuntimeConfiguration{
		Executor: string(executorKind), AgentctlImages: images, AgentMCPURL: mcpEndpoint,
		AgentMCPSource: "default", DataDirectory: dataRoot, LoadedAt: time.Now().UTC(),
	}
	if kubernetesExecutor {
		configuration.AgentMCPSource = "kubernetes_service"
	} else if strings.TrimSpace(config.AgentMCPURL) != "" {
		configuration.AgentMCPSource = "environment_override"
	}
	if kubernetesExecutor {
		if strings.TrimSpace(config.Kubernetes.CodexAuthSecret) != "" {
			configuration.CodexAuth = httpapi.CodexAuthSource{Configured: true, Type: "kubernetes_secret", Location: config.Kubernetes.CodexAuthSecret + "/" + config.Kubernetes.CodexAuthSecretKey}
		}
	} else if strings.TrimSpace(config.CodexAuthFile) != "" {
		configuration.CodexAuth = httpapi.CodexAuthSource{Configured: true, Type: "file", Location: config.CodexAuthFile}
	} else if executorKind == executors.Local {
		if home, err := os.UserHomeDir(); err == nil {
			path := filepath.Join(home, ".codex", "auth.json")
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				configuration.CodexAuth = httpapi.CodexAuthSource{Configured: true, Type: "file", Location: path}
			}
		}
	}
	return configuration
}

// Run owns the platform HTTP lifecycle; it does not own agent processes.
func runServer(ctx context.Context, logger *slog.Logger) error {
	config := loadServerConfiguration()
	kubernetesExecutor := strings.EqualFold(strings.TrimSpace(config.Executor), "kubernetes")
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	dataRoot := strings.TrimSpace(config.DataDir)
	if dataRoot == "" {
		dataRoot = "data"
	}
	dataRoot, err := filepath.Abs(dataRoot)
	if err != nil {
		return fmt.Errorf("resolve platform data directory: %w", err)
	}
	if err = os.MkdirAll(dataRoot, 0o700); err != nil {
		return fmt.Errorf("create platform data directory: %w", err)
	}

	addr := config.HTTPAddr
	if addr == "" {
		addr = "127.0.0.1:8080"
		if kubernetesExecutor {
			addr = "0.0.0.0:8080"
		}
	}
	if kubernetesExecutor {
		host, _, splitErr := net.SplitHostPort(addr)
		if splitErr != nil {
			return fmt.Errorf("HTTP_ADDR must use host:port format for Kubernetes service access: %w", splitErr)
		}
		if ip := net.ParseIP(strings.Trim(host, "[]")); ip != nil && ip.IsLoopback() || strings.EqualFold(host, "localhost") {
			return fmt.Errorf("HTTP_ADDR must bind to a non-loopback interface when ORKEST_EXECUTOR=kubernetes")
		}
	}

	database, err := postgres.Initialize(ctx)
	if err != nil {
		return err
	}
	defer database.Close()
	userRepository := postgres.NewUserPostgresRepository(database)
	users := identity.NewUserRegistrationService(userRepository)
	organizations := organization.NewOrganizationService(postgres.NewOrganizationPostgresRepository(database))
	localAuth := identity.NewLocalAuthenticationService(userRepository, users, organizations)
	bootstrapped, bootstrapErr := localAuth.BootstrapPlatformAdmin(ctx, config.BootstrapAdminUsername, config.BootstrapAdminEmail, config.BootstrapAdminPassword)
	if bootstrapErr != nil {
		return fmt.Errorf("ensure initial local platform administrator: %w", bootstrapErr)
	}
	if bootstrapped {
		logger.Info("ensured initial local platform administrator")
	}
	workspaces := workspace.NewWorkspaceService(postgres.NewWorkspacePostgresRepository(database), organizations)
	skillCatalog := skill.NewCatalogService(postgres.NewSkillCatalogPostgresRepository(database), organizations, workspaces, users)
	var secretBox *secretbox.Box
	if key := config.IntegrationEncryptionKey; key != "" {
		secretBox, err = secretbox.New(key)
		if err != nil {
			return err
		}
	}
	mcpServerService := mcpserver.NewMCPServerService(postgres.NewMCPServerPostgresRepository(database), secretBox, workspaces)
	workspaceEnvironment := workspaceenv.NewWorkspaceEnvironmentService(postgres.NewWorkspaceEnvironmentPostgresRepository(database), workspaces, secretBox)
	executionProfileRepository := postgres.NewExecutionProfileRepository(database)
	profileImages := map[coreruntime.Runtime]string{coreruntime.OpenCode: config.AgentctlOpencodeImage, coreruntime.ClaudeCode: config.AgentctlClaudeCodeImage, coreruntime.Codex: config.AgentctlCodexImage, coreruntime.GitHubCopilot: config.AgentctlGitHubCopilotImage, coreruntime.Kiro: config.AgentctlKiroImage}
	executorName := strings.TrimSpace(config.Executor)
	dockerExecutor := executorName == "" || strings.EqualFold(executorName, string(executors.Docker))
	supportsPrebuiltImages := dockerExecutor || kubernetesExecutor
	imageRepository := config.ExecutionImageRepository
	if kubernetesExecutor {
		imageRepository = ""
	}
	executionProfileService := executionprofile.NewExecutionProfileService(executionProfileRepository, workspaces, imageRepository, profileImages, supportsPrebuiltImages)
	agentRepository := postgres.NewAgentPostgresRepository(database, secretBox)
	agentRuntimeProfileRepository := postgres.NewAgentRuntimeProfilePostgresRepository(database, secretBox)
	agentRuntimeProfiles := agentruntimeprofile.NewAgentRuntimeProfileService(agentRuntimeProfileRepository, workspaces)
	agents := agent.NewAgentDefinitionUseCase(agentRepository, workspaces, mcpServerService, skillCatalog, executionProfileService, agentRuntimeProfiles)
	codeRepositories := coderepository.NewCodeRepositoryService(postgres.NewCodeReposPostgresRepository(database), workspaces, dataRoot, secretBox, githubprovider.NewGitHubProvider(), gitlabprovider.NewGitLabCloudProvider(), gitlabprovider.NewGitLabServerProvider())
	launchRepo := postgres.NewAgentLaunchPostgresRepository(database, secretBox)
	client := agentctlhttp.NewHTTPAgentctlClient(httplog.PropagatingHTTPClient(&http.Client{Timeout: 10 * time.Second}))
	providers := []coderepository.CodingProvider{githubprovider.NewGitHubProvider(), gitlabprovider.NewGitLabCloudProvider(), gitlabprovider.NewGitLabServerProvider()}
	kubernetesConfig := kubernetesengine.EngineConfig{
		Namespace:               config.Kubernetes.Namespace,
		InstallationID:          config.Kubernetes.InstallationID,
		DataPVC:                 config.Kubernetes.DataPVC,
		DataSubpath:             config.Kubernetes.DataSubpath,
		ServiceAccount:          config.Kubernetes.ServiceAccount,
		UID:                     parsePositiveInt64(config.Kubernetes.UID, int64(os.Getuid())),
		GID:                     parsePositiveInt64(config.Kubernetes.GID, int64(os.Getgid())),
		StartupTimeout:          parseDuration(config.Kubernetes.StartupTimeout, 2*time.Minute),
		TerminationGraceSeconds: parsePositiveInt64(config.Kubernetes.TerminationGrace, 10),
		CredentialSources:       credentialSources(config.Kubernetes.CodexAuthSecret, config.Kubernetes.CodexAuthSecretKey),
		ImagePullSecrets:        splitEnvironmentNames(config.Kubernetes.ImagePullSecrets),
		CPURequest:              config.Kubernetes.CPURequest,
		MemoryRequest:           config.Kubernetes.MemoryRequest,
		CPULimit:                config.Kubernetes.CPULimit,
		MemoryLimit:             config.Kubernetes.MemoryLimit,
	}
	var validator executionprofile.PrebuiltValidator
	if kubernetesExecutor {
		kubernetesConfig.Client, err = kubernetesengine.NewInClusterAPI()
		if err != nil {
			return fmt.Errorf("initialize Kubernetes API: %w", err)
		}
		validator = kubernetesimage.NewValidator(kubernetesConfig)
	}
	executorSelection, executorErr := executors.New(ctx, executors.Config{
		Editor:                   executors.EditorConfig{Image: config.EditorImage, ReadOnlyImage: config.EditorReadonlyImage},
		Kind:                     config.Executor,
		DataRoot:                 filepath.Join(dataRoot, "agent-executions"),
		DockerNetwork:            config.AgentctlNetwork,
		CodexAuthFile:            config.CodexAuthFile,
		AgentctlBinary:           config.AgentctlBinary,
		RuntimeImages:            profileImages,
		ProviderEnv:              splitEnvironmentNames(config.AgentProviderEnv),
		Environment:              map[string]string{"ORKEST_GIT_AUTHOR_NAME": config.GitAuthorName, "ORKEST_GIT_AUTHOR_EMAIL": config.GitAuthorEmail},
		CodingProviders:          providers,
		CodingCredentialResolver: codeRepositories,
		Kubernetes:               kubernetesConfig,
	})
	if executorErr != nil {
		return fmt.Errorf("initialize agent executor: %w", executorErr)
	}
	executor := executorSelection.AgentCtlExecutor
	executorKind := executorSelection.Kind
	workspaceMounts := workspacemount.New(postgres.NewWorkspaceHostMountsRepository(database), workspaces, executorKind == executors.Docker)
	defer func() { _ = executorSelection.Close() }()
	completion, completionErr := orchestration.NewLaunchCompletionService(ctx, launchRepo, executor)
	if completionErr != nil {
		return completionErr
	}
	defer completion.Close()
	if err = completion.RecoverPending(ctx); err != nil {
		return err
	}
	communication, communicationErr := orchestration.NewConnectionService(ctx, client, launchRepo, completion)
	if communicationErr != nil {
		return communicationErr
	}
	defer communication.Close()
	defer cancel()

	launchService, err := orchestration.NewLaunchService(launchRepo, executor, client, communication, completion)
	if err != nil {
		return err
	}
	taskRepository := postgres.NewTaskPostgresRepository(database)
	stageIntegrations := workflowstageintegration.NewWorkflowStageIntegrationService(postgres.NewWorkflowStageIntegrationPostgresRepository(database), secretBox, workspaces, codeRepositories, logger, githubstage.NewProvider())
	workflows := workflow.NewWorkflowConfigurationService(postgres.NewWorkflowDefinitionPostgresRepository(database), workspaces, stageIntegrations)
	taskWorkflows := workflowautomation.NewWorkflowAutomationService(postgres.NewTaskTransitionPostgresRepository(database), postgres.NewAutomationEventPostgresRepository(database), workspaces, workflowautomation.WorkflowRuleEvaluator{})
	tasks := task.NewTaskService(taskRepository, postgres.NewTaskCreationPostgresRepository(database), postgres.NewTaskUpdatePostgresRepository(database), taskWorkflows, workspaces)
	var backend taskeditor.EditorExecutor = taskeditor.UnavailableEditorExecutor{}
	if executorSelection.EditorExecutor != nil {
		backend = executorSelection.EditorExecutor
	}
	editorService, err := taskeditor.NewTaskEditorService(tasks, backend, launchService)
	if err != nil {
		return err
	}
	defer editorService.Close()
	if err = editorService.ReconcileStartup(ctx); err != nil {
		return fmt.Errorf("reconcile editors before work recovery: %w", err)
	}
	if executorSelection.EditorExecutor != nil {
		launchService.SetExecutionGuard(editorService)
		tasks.SetEditorMutationGuard(editorService)
		communication.SetExecutionGuard(editorService)
	}
	editorGateway, err := httpapi.NewEditorGateway(editorService, config.EditorOrigin, config.PlatformOrigin)
	if err != nil {
		return err
	}
	if err = communication.ReconnectRecorded(); err != nil {
		return err
	}
	artifacts := artifact.NewArtifactService(postgres.NewArtifactPostgresRepository(database), tasks)
	mcpEndpoint := strings.TrimSpace(config.AgentMCPURL)
	if kubernetesExecutor {
		mcpEndpoint, err = kubernetesAgentMCPURL(config.Kubernetes)
		if err != nil {
			return err
		}
	} else if mcpEndpoint == "" {
		mcpEndpoint = "http://127.0.0.1:8080"
	}
	mcpKey, err := appmcp.AgentToolsTokenKey(dataRoot, config.AgentMCPTokenKey)
	if err != nil {
		return fmt.Errorf("load agent MCP token key: %w", err)
	}
	agentTools, err := appmcp.NewAgentTools(mcpKey, mcpEndpoint, codeRepositories, tasks, artifacts)
	if err != nil {
		return fmt.Errorf("initialize agent MCP tools: %w", err)
	}
	var profileResolver orchestration.ExecutionImageResolver = executionProfileService
	if executorKind == executors.Local {
		profileResolver = localExecutionProfileResolver{}
	}
	dispatcher, err := orchestration.NewTaskDispatcher(orchestration.TaskDispatcherDependencies{
		Agents:       agents,
		Launches:     launchService,
		Sessions:     launchRepo,
		MCPServers:   mcpServerService,
		Profiles:     profileResolver,
		Skills:       skillCatalog,
		Environment:  workspaceEnvironment,
		Mounts:       workspaceMounts,
		Repositories: codeRepositories,
		Credentials:  codeRepositories,
		Tools:        agentTools,
		Artifacts:    artifacts,
		Workflows:    workflows,
	})
	if err != nil {
		return err
	}
	jobRepository := postgres.NewScheduledJobPostgresRepository(database)
	jobService := scheduledjob.NewScheduledJobService(jobRepository, workspaces, agents, codeRepositories)
	jobDispatcher := orchestration.NewJobDispatcher(dispatcher, launchRepo, completion)
	directChats, err := orchestration.NewDirectChatService(launchRepo, dispatcher, launchService)
	if err != nil {
		return err
	}
	integrations := taskintegration.NewTaskIntegrationService(postgres.NewPostgresTaskIntegrationRepository(database), secretBox, workspaces, organizations, postgres.NewPostgresImportedTaskRepository(database), tasks, githubcloud.NewGitHubCloudProvider(), jiraserver.NewJiraServerProvider())
	integrations.SetEditorRemovalGuard(editorService)
	runnerCtx, stopRunner := context.WithCancel(ctx)
	var runnerWG sync.WaitGroup
	runnerWG.Add(1)
	go func() { defer runnerWG.Done(); editorService.Run(runnerCtx) }()
	var builder executionprofile.Builder
	if imageRepository != "" || dockerExecutor {
		registry := imagebuild.RegistryMapping{
			DockerHost:   config.DockerRegistryHost,
			BuildKitHost: config.BuildKitRegistryHost,
		}
		imageStore, buildErr := dockerimage.NewImageStore(registry)
		if buildErr != nil {
			stopRunner()
			return buildErr
		}
		if dockerExecutor {
			validator = imageStore
		}
		if imageRepository != "" {
			builder, buildErr = newImageBuilder(config.ImageBuilder, imageStore, buildkit.Config{
				Binary:     config.BuildctlBinary,
				Address:    config.BuildKitAddr,
				Registry:   registry,
				TLSCA:      config.BuildKitTLSCA,
				TLSCert:    config.BuildKitTLSCert,
				TLSKey:     config.BuildKitTLSKey,
				Daemonless: strings.EqualFold(config.BuildKitDaemonless, "true"),
			})
			if buildErr != nil {
				stopRunner()
				return buildErr
			}
		}
	}
	if builder != nil || validator != nil {
		workerCount := 1
		if configured, parseErr := strconv.Atoi(config.ExecutionProfileBuildWorkers); parseErr == nil && configured > 0 {
			workerCount = configured
		} else if config.ExecutionProfileBuildWorkers != "" {
			logger.Warn("invalid execution profile build worker count; using default", "setting", "ORKEST_EXECUTION_PROFILE_BUILD_WORKERS", "default", workerCount)
		}
		worker := executionprofile.NewExecutionProfileWorker(executionProfileRepository, builder, validator, logger, workerCount)
		runnerWG.Add(1)
		go func() { defer runnerWG.Done(); worker.Run(runnerCtx) }()
	}
	runnerWG.Add(1)
	go func() { defer runnerWG.Done(); integrations.Run(runnerCtx) }()
	runnerWG.Add(1)
	go func() { defer runnerWG.Done(); stageIntegrations.Run(runnerCtx) }()
	execution := workflowautomation.NewWorkflowExecutionService(postgres.NewExecutionCommandPostgresRepository(database), tasks, dispatcher, logger)
	worker := workflowautomation.NewWorkflowAutomationWorker(taskWorkflows, execution, logger)
	runnerWG.Add(1)
	go func() { defer runnerWG.Done(); worker.Run(runnerCtx) }()
	jobWorker := scheduledjob.NewScheduledJobWorker(jobRepository, jobDispatcher, jobService, logger)
	runnerWG.Add(1)
	go func() { defer runnerWG.Done(); jobWorker.Run(runnerCtx) }()
	runnerWG.Add(1)
	go func() { defer runnerWG.Done(); taskcost.RunProjectionWorker(runnerCtx, launchRepo, logger) }()
	router, err := httpapi.NewRouter(ctx, httpapi.RouterDependencies{
		Editor:        editorGateway,
		ScheduledJobs: jobService, JobDispatcher: jobDispatcher,
		Users:             users,
		PlatformOverview:  platformadmin.NewOverviewService(postgres.NewPlatformAdminPostgresRepository(database)),
		PlatformConfig:    platformRuntimeConfiguration(config, dataRoot, executorKind, kubernetesExecutor, mcpEndpoint),
		LocalAuth:         localAuth,
		Organizations:     organizations,
		Workspaces:        workspaces,
		Agents:            agents,
		CodeRepositories:  codeRepositories,
		Tasks:             tasks,
		TaskCosts:         taskcost.NewTaskCostService(postgres.NewTaskCostPostgresRepository(database)),
		Integrations:      integrations,
		StageIntegrations: stageIntegrations,
		MCPServers:        mcpServerService,
		SkillCatalog:      skillCatalog,
		Launches:          launchService,
		Profiles:          executionProfileService,
		RuntimeProfiles:   agentRuntimeProfiles,
		DirectChats:       directChats,
		Workflows:         workflows,
		Automation:        taskWorkflows,
		Environment:       workspaceEnvironment,
		HostMounts:        workspaceMounts,
		Artifacts:         artifacts,
		AgentTools:        agentTools,
	})
	if err != nil {
		stopRunner()
		runnerWG.Wait()
		return err
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if editorGateway.MatchesHost(r.Host) {
			editorGateway.ServeHTTP(w, r)
		} else {
			router.ServeHTTP(w, r)
		}
	})
	server := &http.Server{Addr: addr, Handler: httplog.Middleware(logger)(handler), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	serverErr := httpserver.Run(ctx, logger, "platform", server)
	stopRunner()
	runnerWG.Wait()
	return serverErr
}

type localExecutionProfileResolver struct{}

func (localExecutionProfileResolver) Resolve(context.Context, string, string, coreruntime.Runtime) (string, error) {
	return "", nil
}

func splitEnvironmentNames(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return strings.Split(value, ",")
}

func credentialSources(secret, key string) map[string]enginecontract.CredentialSource {
	if strings.TrimSpace(secret) == "" || strings.TrimSpace(key) == "" {
		return nil
	}
	return map[string]enginecontract.CredentialSource{"codex-auth": {Secret: secret, Key: key}}
}
