package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	appmcp "github.com/josemiguelmelo/orkest/internal/adapters/mcp"
	"github.com/josemiguelmelo/orkest/internal/platform/openapi"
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
	skillmodel "github.com/josemiguelmelo/orkest/internal/server/skill/model"
	"github.com/josemiguelmelo/orkest/internal/server/task"
	"github.com/josemiguelmelo/orkest/internal/server/taskcost"
	"github.com/josemiguelmelo/orkest/internal/server/taskintegration"
	"github.com/josemiguelmelo/orkest/internal/server/workflow"
	"github.com/josemiguelmelo/orkest/internal/server/workflowautomation"
	"github.com/josemiguelmelo/orkest/internal/server/workflowstageintegration"
	"github.com/josemiguelmelo/orkest/internal/server/workspace"
	"github.com/josemiguelmelo/orkest/internal/server/workspaceenv"
	"github.com/josemiguelmelo/orkest/internal/server/workspacemount"
)

// RouterDependencies names the services required by platform routes.
type RouterDependencies struct {
	Editor            *EditorGateway
	ScheduledJobs     *scheduledjob.ScheduledJobService
	JobDispatcher     *orchestration.JobDispatcher
	Users             *identity.UserRegistrationService
	LocalAuth         *identity.LocalAuthenticationService
	Organizations     *organization.OrganizationService
	Workspaces        *workspace.WorkspaceService
	Agents            *agent.AgentDefinitionUseCase
	CodeRepositories  *coderepository.CodeRepositoryService
	Tasks             *task.TaskService
	TaskCosts         *taskcost.TaskCostService
	Integrations      *taskintegration.TaskIntegrationService
	StageIntegrations *workflowstageintegration.WorkflowStageIntegrationService
	MCPServers        *mcpserver.MCPServerService
	SkillCatalog      *skill.CatalogService
	Launches          *orchestration.LaunchService
	Profiles          *executionprofile.ExecutionProfileService
	RuntimeProfiles   *agentruntimeprofile.AgentRuntimeProfileService
	DirectChats       *orchestration.DirectChatService
	Workflows         *workflow.WorkflowConfigurationService
	Automation        *workflowautomation.WorkflowAutomationService
	Environment       *workspaceenv.WorkspaceEnvironmentService
	HostMounts        *workspacemount.WorkspaceMountService
	Artifacts         *artifact.ArtifactService
	AgentTools        *appmcp.AgentTools
	PlatformOverview  *platformadmin.OverviewService
	PlatformConfig    PlatformRuntimeConfiguration
}

// NewRouter validates the served OpenAPI contract before exposing routes.
func NewRouter(ctx context.Context, deps RouterDependencies) (*chi.Mux, error) {
	if deps.Editor == nil {
		return nil, fmt.Errorf("task editor gateway is required")
	}
	if deps.ScheduledJobs == nil {
		return nil, fmt.Errorf("scheduled job service is required")
	}
	if deps.JobDispatcher == nil {
		return nil, fmt.Errorf("scheduled job dispatcher is required")
	}
	if deps.Profiles == nil {
		return nil, fmt.Errorf("execution profile service is required")
	}
	if deps.RuntimeProfiles == nil {
		return nil, fmt.Errorf("agent runtime profile service is required")
	}
	if deps.Launches == nil {
		return nil, fmt.Errorf("task launch service is required")
	}
	if deps.TaskCosts == nil {
		return nil, fmt.Errorf("task cost service is required")
	}
	if deps.DirectChats == nil {
		return nil, fmt.Errorf("direct chat service is required")
	}
	if deps.Workflows == nil {
		return nil, fmt.Errorf("workflow service is required")
	}
	if deps.Integrations == nil {
		return nil, fmt.Errorf("task integration service is required")
	}
	if deps.StageIntegrations == nil {
		return nil, fmt.Errorf("workflow stage integration service is required")
	}
	if _, err := openapi.LoadAndValidateOpenAPIDoc(OpenAPIContract, ctx); err != nil {
		return nil, fmt.Errorf("load platform OpenAPI contract: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	auth, err := newPlatformAuth(ctx, deps.Users, deps.Organizations, deps.LocalAuth)
	if err != nil {
		return nil, err
	}

	router := chi.NewRouter()
	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
	})
	router.Get("/auth/login", auth.login)
	router.Get("/auth/callback", auth.callback)
	router.Get("/auth/methods", auth.methods)
	router.Post("/auth/local/login", auth.localLogin)
	router.Post("/auth/logout", auth.logout)
	if deps.AgentTools != nil {
		router.Handle("/mcp/agent-tools", deps.AgentTools.Handler())
	}
	router.Post("/callbacks/workflow-stage-integrations/{connectionID}", workflowStageCallbackAPI{ingestor: deps.StageIntegrations}.callback)
	router.Group(func(api chi.Router) {
		api.Use(auth.middleware)
		api.Route("/api", func(api chi.Router) {
			api.Get("/me", auth.currentUser)
			api.Put("/me/password", accountAPI{accounts: auth.local}.changePassword)
			api.Post("/users/{userID}/platform-admin", accountAPI{users: deps.Users}.promotePlatformAdmin)
			if deps.PlatformOverview != nil {
				platformAdminAPI{users: deps.Users, overview: deps.PlatformOverview, configuration: deps.PlatformConfig}.routes(api)
			}
			api.Post("/organizations/{orgID}/accounts", accountAPI{accounts: auth.local}.provision)
			deps.Editor.routes(api)
			api.Get("/runtime-providers", listRuntimeProviders)
			organizationAPI{organizations: deps.Organizations, workspaces: deps.Workspaces}.routes(api)
			agentAPI{agents: deps.Agents}.routes(api)
			executionProfileAPI{service: deps.Profiles}.routes(api)
			agentRuntimeProfileAPI{service: deps.RuntimeProfiles}.routes(api)
			if deps.SkillCatalog != nil {
				skillAPI{service: deps.SkillCatalog, scope: skillmodel.ScopeGlobal}.routes(api, "/skills")
				skillAPI{service: deps.SkillCatalog, scope: skillmodel.ScopeOrganization}.routes(api, "/organizations/{orgID}/skills")
				skillAPI{service: deps.SkillCatalog, scope: skillmodel.ScopeWorkspace}.routes(api, "/organizations/{orgID}/workspaces/{workspaceID}/skills")
			}
			if deps.MCPServers != nil {
				mcpServerAPI{service: deps.MCPServers}.routes(api)
			}
			if deps.Environment != nil {
				workspaceEnvironmentAPI{service: deps.Environment}.routes(api)
			}
			if deps.HostMounts != nil {
				workspaceHostMountsAPI{service: deps.HostMounts}.routes(api)
			}
			codeRepositoryAPI{repositories: deps.CodeRepositories}.routes(api)
			codingIntegrationAPI{service: deps.CodeRepositories}.routes(api)
			taskAPI{tasks: deps.Tasks, automation: deps.Automation}.routes(api)
			artifactAPI{service: deps.Artifacts}.routes(api)
			workflowAPI{service: deps.Workflows}.routes(api)
			taskRunAPI{tasks: deps.Tasks, launches: deps.Launches}.routes(api)
			taskCostAPI{tasks: deps.Tasks, service: deps.TaskCosts}.routes(api)
			directChatAPI{chats: deps.DirectChats, agents: deps.Agents, workspaces: deps.Workspaces}.routes(api)
			taskIntegrationAPI{service: deps.Integrations}.routes(api)
			scheduledJobAPI{service: deps.ScheduledJobs, launches: deps.Launches, dispatcher: deps.JobDispatcher}.routes(api)
			workflowStageIntegrationAPI{service: deps.StageIntegrations}.routes(api)
		})
	})
	openapi.Enable(router, "Orkest API", OpenAPIContract)
	mountWeb(router, os.Getenv("ORKEST_WEB_DIR"))
	return router, nil
}
