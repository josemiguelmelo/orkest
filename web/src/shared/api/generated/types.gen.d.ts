export type ClientOptions = {
    baseUrl: `${string}://${string}` | (string & {});
};
export type TaskCostAmount = {
    /**
     * Exact decimal. No binary floating-point conversion is required.
     */
    amount: string;
    /**
     * Currency code or nonmonetary unit such as credits. Unlike units are never added.
     */
    unit: string;
    /**
     * Alternative valuations of the same usage; never add reported and estimated totals.
     */
    source: 'reported' | 'estimated';
};
export type TaskCostSummary = {
    totals: Array<TaskCostAmount>;
    stages: Array<TaskCostStage>;
    unattributed: Array<TaskCostAmount>;
    coverage: string;
    provisional: boolean;
    runCount: number;
    /**
     * Visit breakdown includes at most 1000 runs in stable ID order. Task and stage totals include all known runs. Paginate run details to inspect all work.
     */
    truncated: boolean;
};
export type TaskCostStage = {
    workflowId: string;
    stageId: string;
    name: string;
    totals: Array<TaskCostAmount>;
    visitCount?: number;
    visits: Array<TaskCostVisit>;
    coverage: string;
};
export type TaskCostVisit = {
    stageVersion: number;
    name: string;
    totals: Array<TaskCostAmount>;
    runCount: number;
    coverage: string;
};
export type TaskCostVisitPage = {
    visits: Array<TaskCostVisit>;
    nextCursor?: string;
};
/**
 * Native billable categories where known. Categories may overlap according to source semantics and must not be added without qualification.
 */
export type TaskCostTokens = {
    input?: number;
    output?: number;
    cacheRead?: number;
    cacheWrite?: number;
    reasoning?: number;
};
export type TaskCostRun = {
    runId: string;
    taskSessionId: string;
    workflowId?: string;
    stageId?: string;
    stageVersion: number;
    stageName?: string;
    attribution: string;
    runtime?: string;
    provider?: string;
    model?: string;
    tokens?: TaskCostTokens;
    totals: Array<TaskCostAmount>;
    coverage: string;
    provisional: boolean;
    createdAt: string;
};
export type TaskCostRunPage = {
    runs: Array<TaskCostRun>;
    nextCursor?: string;
};
export type TaskCostValuation = {
    source: string;
    amount?: string;
    unit?: string;
    rateVersion?: string;
    effectiveDate?: string;
    reference?: string;
    inputs?: {
        [key: string]: unknown;
    };
    coverage: string;
    reason?: string;
};
export type TaskCostObservation = {
    id: number;
    runId?: string;
    source: string;
    observationId: string;
    revision: number;
    /**
     * Normalized usage evidence; excludes prompts and credentials.
     */
    payload: {
        [key: string]: unknown;
    };
    valuations: Array<TaskCostValuation>;
    coverage: string;
    reason?: string;
};
export type TaskCostObservationPage = {
    observations: Array<TaskCostObservation>;
    nextCursor?: string;
};
export type PlatformAdminOverview = {
    enabledUsers: number;
    organizations: number;
    workspaces: number;
    runsLast30Days: number;
};
export type PlatformRuntimeConfiguration = {
    executor: string;
    agentctlImages: {
        [key: string]: string;
    };
    agentMcpUrl: string;
    agentMcpSource: 'default' | 'environment_override' | 'kubernetes_service';
    dataDirectory: string;
    codexAuth: CodexAuthSource;
    loadedAt: string;
};
export type CodexAuthSource = {
    configured: boolean;
    type: '' | 'file' | 'kubernetes_secret';
    location?: string;
};
export type TaskEditorStatus = {
    state: 'ready' | 'stopped' | 'unavailable' | 'failed';
    mode?: 'ro' | 'rw';
    generation?: string;
    /**
     * One-use launch URL; expires after one minute. Contains a grant in its fragment; do not log or persist it.
     */
    launchUrl?: string;
    missing?: Array<{
        registrationId: string;
        providerName: string;
        name: string;
    }>;
};
export type SkillInput = {
    /**
     * Complete SKILL.md including required frontmatter
     */
    skillMD: string;
};
export type Skill = {
    id: string;
    scope: 'global' | 'organization' | 'workspace';
    organizationId?: string;
    workspaceId?: string;
    skillMD: string;
    createdAt: string;
    updatedAt: string;
};
export type Skills = Array<Skill>;
export type CurrentUser = {
    user: User;
    organizations: Array<Organization>;
    readonly platformAdmin: boolean;
    readonly hasLocalPassword: boolean;
};
export type User = {
    id: string;
    username: string;
    email: string;
};
export type Organization = {
    id: string;
    name: string;
    role?: 'owner' | 'admin' | 'member';
};
export type Workspace = {
    id: string;
    organizationId: string;
    name: string;
    role?: 'owner' | 'admin' | 'member' | 'viewer';
};
export type WorkspaceHostMount = {
    /**
     * Absolute clean file or directory path on the Docker daemon host
     */
    source: string;
    /**
     * Clean path beneath /mnt/host or home-relative ~/ resolved to the private agent session home; targets must not overlap
     */
    target: string;
    readOnly: boolean;
};
export type WorkspaceHostMountSettings = {
    enabled: boolean;
    mounts: Array<WorkspaceHostMount>;
};
export type WorkspaceEnvironmentInput = {
    value: string;
    secret?: boolean;
};
export type WorkspaceEnvironmentValue = {
    name: string;
    secret: boolean;
    /**
     * Omitted for secrets
     */
    value?: string;
};
export type Membership = {
    user: User;
    role: 'owner' | 'admin' | 'member' | 'viewer';
};
export type ArtifactContent = unknown & {
    mediaType: string;
    text?: string;
    url?: string;
    metadata?: {
        [key: string]: unknown;
    };
};
export type PublishArtifactInput = {
    artifactId?: string;
    expectedRevision: number;
    idempotencyKey: string;
    kind: string;
    title: string;
    outputName?: string;
    content: ArtifactContent;
};
export type ArtifactRevision = {
    id: string;
    artifactId: string;
    number: number;
    kind: string;
    title: string;
    outputName?: string;
    content: ArtifactContent;
    createdBy: string;
    producingRunId?: string;
    stageId: string;
    stageVersion: number;
    createdAt: string;
};
export type ArtifactOutput = {
    name: string;
    kind: string;
};
export type ArtifactInput = {
    name: string;
    sourceStageId: string;
    outputName: string;
    required: boolean;
};
export type WorkflowStage = {
    artifactInputs?: Array<ArtifactInput>;
    artifactOutputs?: Array<ArtifactOutput>;
    id: string;
    name: string;
    description: string;
    /**
     * Optional stage instructions; maximum 32768 UTF-8 bytes. Sent with task details at every work start.
     */
    customPrompt?: string;
    responsibleAgentId: string;
};
export type WorkflowStageIntegrationProvider = {
    provider: string;
    configSchema: {
        [key: string]: unknown;
    };
    actions: Array<WorkflowStageIntegrationAction>;
};
export type WorkflowStageIntegrationAction = {
    id: string;
    name: string;
    parametersSchema: {
        [key: string]: unknown;
    };
};
export type WorkflowStageIntegration = {
    id: string;
    workspaceId: string;
    provider: string;
    name: string;
    enabled: boolean;
    codingIntegrationId: string;
    repositoryIds: Array<string>;
    config: {
        [key: string]: unknown;
    };
    version: number;
    configuredBy: string;
    updatedAt: string;
};
export type WorkflowStageIntegrationInput = {
    provider: string;
    name: string;
    enabled: boolean;
    codingIntegrationId: string;
    repositoryIds: Array<string>;
    config: {
        [key: string]: unknown;
    };
    /**
     * Zero on creation; current version required on update.
     */
    version: number;
};
export type WorkflowStageIngestionReceipt = {
    duplicate: boolean;
    ignored: boolean;
};
export type WorkflowStageIntegrationStatusPage = {
    items: Array<WorkflowStageIntegrationStatus>;
    /**
     * Opaque cursor for the next page of older activity
     */
    nextCursor?: string;
};
export type WorkflowStageIntegrationStatus = {
    id: string;
    taskId: string;
    ruleId: string;
    stageVersion: number;
    actionId: string;
    state: string;
    error: string;
    createdAt: string;
};
export type WorkflowAutomationRule = {
    id: string;
    enabled: boolean;
    event: 'stage_entered' | 'run_succeeded' | 'stage_completed' | 'integration_action';
    sourceStageId: string;
    action: 'move_task' | 'start_work' | 'call_agent';
    targetStageId?: string;
    integration?: WorkflowIntegrationTrigger;
    /**
     * Required for call_agent; optional instructions for the destination stage agent launch with move_task.
     */
    promptText?: string;
    sessionPolicy?: 'continue_or_create_if_absent' | 'new';
};
export type WorkflowIntegrationTrigger = {
    connectionId: string;
    actionId: string;
    parameters: {
        [key: string]: unknown;
    };
};
export type WorkflowInput = {
    name: string;
};
export type WorkspaceWorkflow = {
    id: string;
    name: string;
    version: number;
    /**
     * Stage for new tasks; independent of display order.
     */
    initialStageId: string;
    /**
     * Closed stage; independent of display order.
     */
    closedStageId: string;
    rules: Array<WorkflowAutomationRule>;
    /**
     * User who last configured automation; assigned by the server.
     */
    configuredBy?: string;
    stages: Array<WorkflowStage>;
};
export type TaskTransition = {
    stageId?: string;
    stageVersion: number;
    action: 'move' | 'start' | 'complete';
    commandId: string;
    sessionMode?: 'continue' | 'new';
    promptText?: string;
};
export type TaskInput = {
    /**
     * Explicitly start another work step after a failed run; active execution conflicts.
     */
    startWork?: boolean;
    /**
     * Session choice when explicitly starting work. Defaults to a fresh session; continue explicitly to reuse a saved session.
     */
    sessionMode?: 'continue' | 'new';
    /**
     * Optional initial prompt for a user-started work step.
     */
    promptText?: string;
    commandId?: string;
    title: string;
    /**
     * Required when creating a task; immutable after creation.
     */
    workflowId?: string;
    description?: string;
    stageVersion?: number;
    /**
     * Stable workspace workflow stage ID
     */
    status?: string;
    assigneeAgentId?: string;
    labels?: Array<string>;
    repositoryIds?: Array<string>;
};
export type Task = {
    id: string;
    workspaceId: string;
    workflowId: string;
    title: string;
    description: string;
    sourceProvider: string;
    sourceId?: string;
    /**
     * Source link, possibly empty for draft items.
     */
    sourceUrl?: string;
    stageVersion?: number;
    /**
     * A durable automation event is waiting to be processed.
     */
    automationPending?: boolean;
    stageWorkState?: StageWorkState;
    closed?: boolean;
    /**
     * Stable workspace workflow stage ID
     */
    status: string;
    assigneeAgentId?: string;
    labels: Array<string>;
    repositories: Array<TaskRepository>;
    createdAt: string;
    updatedAt: string;
};
export type StageWorkState = 'idle' | 'queued' | 'running' | 'completed' | 'failed';
export type TaskRepository = {
    id: string;
    providerName: string;
    name: string;
    url: string;
};
export type TaskComment = {
    id: string;
    workspaceId: string;
    taskId: string;
    authorUserId: string;
    body: string;
    createdAt: string;
};
export type TaskRun = {
    executionImage?: string;
    recoveryBlocked?: boolean;
    executionState?: string;
    queuePaused?: boolean;
    queueDepth?: number;
    runId: string;
    taskSessionId?: string;
    taskId: string;
    status: string;
    failureStage?: string;
    failureReason?: string;
    lastSequence: number;
    updatedAt: string;
};
export type DirectAgentConversation = {
    id: string;
    agentId: string;
    createdAt: string;
};
export type QuestionResponseRequest = {
    taskSessionId: string;
    sessionId: string;
    commandId: string;
    submissionId: string;
    answer: {
        action: 'accept' | 'decline' | 'cancel';
        /**
         * Values matching the original question schema
         */
        content?: {
            [key: string]: unknown;
        };
    };
};
export type TaskRunEvent = {
    runId: string;
    sequence: number;
    payload: {
        [key: string]: unknown;
    };
};
/**
 * Supply exactly one image reference matching the image source. Toolchain mode requires a runtime. Prebuilt mode derives compatible runtimes from the image.
 */
export type ExecutionProfileInput = {
    name: string;
    description: string;
    runtime?: 'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro';
    /**
     * For older clients, inferred from the single image reference supplied when omitted.
     */
    imageSource?: 'prebuilt' | 'toolchain';
    /**
     * Published final agentctl image. Required for prebuilt mode.
     */
    prebuiltImage?: string;
    /**
     * Published image to compose with the runtime. Required for toolchain mode.
     */
    toolchainImage?: string;
    generation?: number;
};
export type ExecutionProfile = ExecutionProfileInput & {
    id: string;
    workspaceId: string;
    imageSource: 'prebuilt' | 'toolchain';
    generation: number;
    status: string;
    executionImage: string;
    executionRuntimes: Array<'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro'>;
    buildError: string;
    createdAt: string;
    updatedAt: string;
};
export type ExecutionProfileBuild = {
    id: string;
    profileId: string;
    workspaceId: string;
    generation: number;
    runtime?: 'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro';
    imageSource: 'prebuilt' | 'toolchain';
    prebuiltImage?: string;
    resolvedPrebuilt?: string;
    toolchainImage?: string;
    baseImage: string;
    runtimeVersion?: string;
    resolvedToolchain?: string;
    resolvedBase?: string;
    destination: string;
    status: string;
    executionImage: string;
    executionRuntimes: Array<'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro'>;
    buildError: string;
    createdAt: string;
};
export type Agent = {
    executionProfileId?: string;
    runtimeProfileId?: string;
    id: string;
    workspaceId: string;
    name: string;
    runtime: 'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro';
    provider: string;
    model: string;
    description: string;
    systemPrompt: string;
    permissionPolicy: 'ask' | 'autonomous';
    mcpServerIds: Array<string>;
    skillIds: Array<string>;
    hasConfiguration: boolean;
};
export type AgentRuntimeProfileInput = {
    name: string;
    runtime: 'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro';
    modelProvider: string;
    modelIdentifier: string;
};
export type AgentRuntimeProfile = AgentRuntimeProfileInput & {
    id: string;
    workspaceId: string;
    createdAt: string;
    updatedAt: string;
    hasConfiguration?: boolean;
};
export type RuntimeProvider = {
    runtime: 'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro';
    configuration: Array<RuntimeConfigurationOption>;
};
export type RuntimeConfigurationOption = {
    name: string;
    description: string;
    required: boolean;
    sensitive: boolean;
};
export type McpServer = {
    id: string;
    workspaceId: string;
    name: string;
    transport: 'http' | 'stdio';
    /**
     * HTTP endpoint; empty for stdio.
     */
    url: string;
    command?: string;
    args?: Array<string>;
    hasHeaders: boolean;
    hasEnvironment: boolean;
};
export type CodeRepository = {
    id: string;
    workspaceId: string;
    providerName: 'github' | 'gitlab_cloud' | 'gitlab_server';
    url: string;
    integrationId?: string;
    providerRepositoryId?: string;
    defaultBranch: string;
    name?: string;
    private: boolean;
};
export type CodingIntegrationInput = {
    name: string;
    providerName: 'github' | 'gitlab_cloud' | 'gitlab_server';
    providerConfig?: {
        [key: string]: unknown;
    };
};
export type CodingIntegration = {
    id: string;
    workspaceId: string;
    name: string;
    providerName: 'github' | 'gitlab_cloud' | 'gitlab_server';
    providerConfig: {
        [key: string]: unknown;
    };
    /**
     * Provider HTTPS base URL ending in a slash.
     */
    readonly baseUrl: string;
    updatedAt?: string;
};
export type CodingProvider = {
    providerName: 'github' | 'gitlab_cloud' | 'gitlab_server';
    configSchema: {
        [key: string]: unknown;
    };
};
export type CodingRepository = {
    id: string;
    name: string;
    cloneUrl: string;
    private: boolean;
    defaultBranch: string;
};
export type CodingRepositoryPage = {
    repositories: Array<CodingRepository>;
    nextPage?: number;
};
export type CodingIntegrationValidation = {
    connected: boolean;
};
export type CodeRepositoryCreate = {
    integrationId: string;
    providerRepositoryId: string;
};
export type TaskIntegrationInput = {
    workflowId: string;
    provider: string;
    name: string;
    enabled?: boolean;
    config: TaskIntegrationConfig;
    labels?: Array<string>;
    interval?: string;
};
export type TaskIntegration = {
    id: string;
    workspaceId: string;
    workflowId: string;
    provider: string;
    name: string;
    enabled: boolean;
    config: TaskIntegrationConfig;
    labels: Array<string>;
    interval: string;
    lastSynced?: string;
    lastError?: string;
    createdAt: string;
    updatedAt: string;
};
/**
 * Provider-defined config. Retrieve allowed fields and constraints from GET /api/task-integration-providers.
 */
export type TaskIntegrationConfig = {
    [key: string]: unknown;
};
export type TaskIntegrationProvider = {
    provider: string;
    /**
     * JSON Schema that validates the provider-specific TaskIntegrationInput config.
     */
    configSchema: {
        [key: string]: unknown;
    };
};
export type Error = {
    error: string;
};
export type OperationStatus = {
    status: string;
};
export type JobSchedule = {
    /**
     * Daily, weekly, or standard five-field crontab schedule.
     */
    frequency: 'daily' | 'weekly' | 'cron';
    timeZone: string;
    /**
     * Required for cron frequency; standard five-field expression interpreted in timeZone.
     */
    cronExpression?: string;
    hour: number;
    minute: number;
    weekday: number;
};
export type ScheduledJobInput = {
    name: string;
    instructions: string;
    agentId: string;
    repositoryScope: 'none' | 'selected' | 'all';
    repositoryIds: Array<string>;
    schedule: JobSchedule;
    enabled: boolean;
    maxDurationMinutes: number;
};
export type ScheduledJob = ScheduledJobInput & {
    id: string;
    workspaceId: string;
    revision: number;
    authorizedBy: string;
    nextDueAt: string;
    createdAt: string;
};
export type ScheduledJobRun = {
    id: string;
    jobId: string;
    workspaceId: string;
    revision: number;
    input: ScheduledJobInput;
    repositoryIds: Array<string>;
    scheduledFor: string;
    state: string;
    reason: string;
    runId: string;
    commandId: string;
    createdAt: string;
    cancelRequested: boolean;
};
export type CurrentUserWritable = {
    user: User;
    organizations: Array<Organization>;
};
export type WorkflowStageIntegrationInputWritable = {
    provider: string;
    name: string;
    enabled: boolean;
    codingIntegrationId: string;
    repositoryIds: Array<string>;
    config: {
        [key: string]: unknown;
    };
    /**
     * Required on creation; omit to preserve on update.
     */
    webhookSecret?: string;
    /**
     * Zero on creation; current version required on update.
     */
    version: number;
};
export type AgentRuntimeProfileInputWritable = {
    name: string;
    runtime: 'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro';
    modelProvider: string;
    modelIdentifier: string;
    /**
     * Runtime environment values; values are write-only and encrypted at rest.
     */
    configuration?: {
        [key: string]: string;
    };
};
export type AgentRuntimeProfileWritable = AgentRuntimeProfileInputWritable & {
    id: string;
    workspaceId: string;
    createdAt: string;
    updatedAt: string;
    hasConfiguration?: boolean;
};
export type CodingIntegrationInputWritable = {
    name: string;
    providerName: 'github' | 'gitlab_cloud' | 'gitlab_server';
    providerConfig?: {
        [key: string]: unknown;
    };
    credential?: string;
};
export type CodingIntegrationWritable = {
    id: string;
    workspaceId: string;
    name: string;
    providerName: 'github' | 'gitlab_cloud' | 'gitlab_server';
    providerConfig: {
        [key: string]: unknown;
    };
    updatedAt?: string;
};
export type TaskIntegrationInputWritable = {
    workflowId: string;
    provider: string;
    name: string;
    enabled?: boolean;
    config: TaskIntegrationConfig;
    labels?: Array<string>;
    interval?: string;
    credential?: string;
};
export type NamedResource = {
    name: string;
};
export type OrganizationRole = {
    role: 'owner' | 'admin' | 'member';
};
export type WorkspaceRole = {
    role: 'admin' | 'member' | 'viewer';
};
export type AgentDefinition = {
    name: string;
    runtime: 'opencode' | 'claude-code' | 'codex' | 'github-copilot' | 'kiro';
    provider: string;
    model: string;
    description: string;
    systemPrompt: string;
    /**
     * Ask preserves provider approval prompts; autonomous disables interactive approval. Native sandbox behavior varies by provider; task environments remain isolated.
     */
    permissionPolicy: 'ask' | 'autonomous';
    /**
     * Profile ID; empty string clears the selection.
     */
    executionProfileId?: string;
    /**
     * Runtime profile ID; empty string uses manual model settings.
     */
    runtimeProfileId?: string;
    mcpServerIds?: Array<string>;
    skillIds?: Array<string>;
    /**
     * Runtime environment values; values are write-only and encrypted at rest.
     */
    configuration?: {
        [key: string]: string;
    };
};
/**
 * Transport is required and immutable; use http or stdio. HTTP requires a URL; stdio requires an absolute executable. Transport-specific fields cannot be mixed.
 */
export type McpServerInput = {
    name: string;
    transport: 'http' | 'stdio';
    url?: string;
    command?: string;
    /**
     * Literal arguments; never include credentials. Omitted preserves existing arguments; an empty array clears them.
     */
    args?: Array<string>;
    /**
     * HTTP only. Omitted preserves; an empty object clears.
     */
    headers?: {
        [key: string]: string;
    };
    /**
     * Stdio only. Encrypted and write-only. Omitted preserves; an empty object clears.
     */
    environment?: {
        [key: string]: string;
    };
};
export type CodeRepositoryCreate2 = CodeRepositoryCreate;
export type TaskIntegration2 = TaskIntegrationInputWritable;
export type ListTaskCostObservationsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        runID: string;
    };
    query?: {
        after?: string;
        limit?: number;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/costs/runs/{runID}/observations';
};
export type ListTaskCostObservationsErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListTaskCostObservationsError = ListTaskCostObservationsErrors[keyof ListTaskCostObservationsErrors];
export type ListTaskCostObservationsResponses = {
    /**
     * Observation page
     */
    200: TaskCostObservationPage;
};
export type ListTaskCostObservationsResponse = ListTaskCostObservationsResponses[keyof ListTaskCostObservationsResponses];
export type GetTaskCostsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: {
        includeVisits?: boolean;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/costs';
};
export type GetTaskCostsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetTaskCostsError = GetTaskCostsErrors[keyof GetTaskCostsErrors];
export type GetTaskCostsResponses = {
    /**
     * Task cost summary
     */
    200: TaskCostSummary;
};
export type GetTaskCostsResponse = GetTaskCostsResponses[keyof GetTaskCostsResponses];
export type ListTaskCostVisitsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query: {
        workflowId: string;
        stageId: string;
        after?: string;
        limit?: number;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/costs/visits';
};
export type ListTaskCostVisitsErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListTaskCostVisitsError = ListTaskCostVisitsErrors[keyof ListTaskCostVisitsErrors];
export type ListTaskCostVisitsResponses = {
    /**
     * Visit page
     */
    200: TaskCostVisitPage;
};
export type ListTaskCostVisitsResponse = ListTaskCostVisitsResponses[keyof ListTaskCostVisitsResponses];
export type ListTaskCostRunsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: {
        after?: string;
        limit?: number;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/costs/runs';
};
export type ListTaskCostRunsErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListTaskCostRunsError = ListTaskCostRunsErrors[keyof ListTaskCostRunsErrors];
export type ListTaskCostRunsResponses = {
    /**
     * Run cost page
     */
    200: TaskCostRunPage;
};
export type ListTaskCostRunsResponse = ListTaskCostRunsResponses[keyof ListTaskCostRunsResponses];
export type StopTaskEditorData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/editor';
};
export type StopTaskEditorErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Editor backend unavailable
     */
    503: Error;
};
export type StopTaskEditorError = StopTaskEditorErrors[keyof StopTaskEditorErrors];
export type StopTaskEditorResponses = {
    /**
     * Editor state
     */
    200: TaskEditorStatus;
};
export type StopTaskEditorResponse = StopTaskEditorResponses[keyof StopTaskEditorResponses];
export type GetTaskEditorData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/editor';
};
export type GetTaskEditorErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Editor backend unavailable
     */
    503: Error;
};
export type GetTaskEditorError = GetTaskEditorErrors[keyof GetTaskEditorErrors];
export type GetTaskEditorResponses = {
    /**
     * Editor state
     */
    200: TaskEditorStatus;
};
export type GetTaskEditorResponse = GetTaskEditorResponses[keyof GetTaskEditorResponses];
export type OpenTaskEditorData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/editor';
};
export type OpenTaskEditorErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Editor backend unavailable
     */
    503: Error;
};
export type OpenTaskEditorError = OpenTaskEditorErrors[keyof OpenTaskEditorErrors];
export type OpenTaskEditorResponses = {
    /**
     * Editor state
     */
    200: TaskEditorStatus;
};
export type OpenTaskEditorResponse = OpenTaskEditorResponses[keyof OpenTaskEditorResponses];
export type ReceiveWorkflowStageCallbackData = {
    body: {
        [key: string]: unknown;
    };
    path: {
        connectionID: string;
    };
    query?: never;
    url: '/callbacks/workflow-stage-integrations/{connectionID}';
};
export type ReceiveWorkflowStageCallbackErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Callback body too large
     */
    413: Error;
    /**
     * Callback persistence unavailable
     */
    503: Error;
};
export type ReceiveWorkflowStageCallbackError = ReceiveWorkflowStageCallbackErrors[keyof ReceiveWorkflowStageCallbackErrors];
export type ReceiveWorkflowStageCallbackResponses = {
    /**
     * Duplicate or authenticated ignored event
     */
    200: WorkflowStageIngestionReceipt;
    /**
     * Events durably accepted
     */
    202: WorkflowStageIngestionReceipt;
};
export type ReceiveWorkflowStageCallbackResponse = ReceiveWorkflowStageCallbackResponses[keyof ReceiveWorkflowStageCallbackResponses];
export type ListWorkflowStageIntegrationProvidersData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/workflow-stage-integration-providers';
};
export type ListWorkflowStageIntegrationProvidersErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
};
export type ListWorkflowStageIntegrationProvidersError = ListWorkflowStageIntegrationProvidersErrors[keyof ListWorkflowStageIntegrationProvidersErrors];
export type ListWorkflowStageIntegrationProvidersResponses = {
    /**
     * Provider and action catalog
     */
    200: Array<WorkflowStageIntegrationProvider>;
};
export type ListWorkflowStageIntegrationProvidersResponse = ListWorkflowStageIntegrationProvidersResponses[keyof ListWorkflowStageIntegrationProvidersResponses];
export type ListWorkflowStageIntegrationsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflow-stage-integrations';
};
export type ListWorkflowStageIntegrationsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type ListWorkflowStageIntegrationsError = ListWorkflowStageIntegrationsErrors[keyof ListWorkflowStageIntegrationsErrors];
export type ListWorkflowStageIntegrationsResponses = {
    /**
     * Workspace stage integration connections
     */
    200: Array<WorkflowStageIntegration>;
};
export type ListWorkflowStageIntegrationsResponse = ListWorkflowStageIntegrationsResponses[keyof ListWorkflowStageIntegrationsResponses];
export type CreateWorkflowStageIntegrationData = {
    body: WorkflowStageIntegrationInputWritable;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflow-stage-integrations';
};
export type CreateWorkflowStageIntegrationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Encryption unavailable
     */
    503: Error;
};
export type CreateWorkflowStageIntegrationError = CreateWorkflowStageIntegrationErrors[keyof CreateWorkflowStageIntegrationErrors];
export type CreateWorkflowStageIntegrationResponses = {
    /**
     * Stage integration created
     */
    201: WorkflowStageIntegration;
};
export type CreateWorkflowStageIntegrationResponse = CreateWorkflowStageIntegrationResponses[keyof CreateWorkflowStageIntegrationResponses];
export type DeleteWorkflowStageIntegrationData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        connectionID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflow-stage-integrations/{connectionID}';
};
export type DeleteWorkflowStageIntegrationErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type DeleteWorkflowStageIntegrationError = DeleteWorkflowStageIntegrationErrors[keyof DeleteWorkflowStageIntegrationErrors];
export type DeleteWorkflowStageIntegrationResponses = {
    /**
     * Stage integration deleted
     */
    204: void;
};
export type DeleteWorkflowStageIntegrationResponse = DeleteWorkflowStageIntegrationResponses[keyof DeleteWorkflowStageIntegrationResponses];
export type UpdateWorkflowStageIntegrationData = {
    body: WorkflowStageIntegrationInputWritable;
    path: {
        orgID: string;
        workspaceID: string;
        connectionID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflow-stage-integrations/{connectionID}';
};
export type UpdateWorkflowStageIntegrationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type UpdateWorkflowStageIntegrationError = UpdateWorkflowStageIntegrationErrors[keyof UpdateWorkflowStageIntegrationErrors];
export type UpdateWorkflowStageIntegrationResponses = {
    /**
     * Stage integration updated
     */
    200: WorkflowStageIntegration;
};
export type UpdateWorkflowStageIntegrationResponse = UpdateWorkflowStageIntegrationResponses[keyof UpdateWorkflowStageIntegrationResponses];
export type ValidateWorkflowStageIntegrationData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        connectionID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflow-stage-integrations/{connectionID}/validate';
};
export type ValidateWorkflowStageIntegrationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type ValidateWorkflowStageIntegrationError = ValidateWorkflowStageIntegrationErrors[keyof ValidateWorkflowStageIntegrationErrors];
export type ValidateWorkflowStageIntegrationResponses = {
    /**
     * Connection validated
     */
    200: {
        status: string;
    };
};
export type ValidateWorkflowStageIntegrationResponse = ValidateWorkflowStageIntegrationResponses[keyof ValidateWorkflowStageIntegrationResponses];
export type ListWorkflowStageIntegrationStatusData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        connectionID: string;
    };
    query?: {
        /**
         * Opaque cursor for older activity
         */
        cursor?: string;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflow-stage-integrations/{connectionID}/status';
};
export type ListWorkflowStageIntegrationStatusErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type ListWorkflowStageIntegrationStatusError = ListWorkflowStageIntegrationStatusErrors[keyof ListWorkflowStageIntegrationStatusErrors];
export type ListWorkflowStageIntegrationStatusResponses = {
    /**
     * Callback and observation diagnostics
     */
    200: WorkflowStageIntegrationStatusPage;
};
export type ListWorkflowStageIntegrationStatusResponse = ListWorkflowStageIntegrationStatusResponses[keyof ListWorkflowStageIntegrationStatusResponses];
export type RetryWorkflowStageIntegrationEventData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        eventID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflow-stage-integrations/events/{eventID}/retry';
};
export type RetryWorkflowStageIntegrationEventErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type RetryWorkflowStageIntegrationEventError = RetryWorkflowStageIntegrationEventErrors[keyof RetryWorkflowStageIntegrationEventErrors];
export type RetryWorkflowStageIntegrationEventResponses = {
    /**
     * Eligible blocked effect queued for explicit retry
     */
    204: void;
};
export type RetryWorkflowStageIntegrationEventResponse = RetryWorkflowStageIntegrationEventResponses[keyof RetryWorkflowStageIntegrationEventResponses];
export type ListRuntimeProvidersData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/runtime-providers';
};
export type ListRuntimeProvidersResponses = {
    /**
     * Runtime providers and supported environment configuration
     */
    200: Array<RuntimeProvider>;
};
export type ListRuntimeProvidersResponse = ListRuntimeProvidersResponses[keyof ListRuntimeProvidersResponses];
export type ListAgentRuntimeProfilesData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-runtime-profiles';
};
export type ListAgentRuntimeProfilesErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type ListAgentRuntimeProfilesError = ListAgentRuntimeProfilesErrors[keyof ListAgentRuntimeProfilesErrors];
export type ListAgentRuntimeProfilesResponses = {
    /**
     * Runtime profiles
     */
    200: Array<AgentRuntimeProfile>;
};
export type ListAgentRuntimeProfilesResponse = ListAgentRuntimeProfilesResponses[keyof ListAgentRuntimeProfilesResponses];
export type CreateAgentRuntimeProfileData = {
    body: AgentRuntimeProfileInputWritable;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-runtime-profiles';
};
export type CreateAgentRuntimeProfileErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type CreateAgentRuntimeProfileError = CreateAgentRuntimeProfileErrors[keyof CreateAgentRuntimeProfileErrors];
export type CreateAgentRuntimeProfileResponses = {
    /**
     * Runtime profile created and applied to linked agents
     */
    201: AgentRuntimeProfile;
};
export type CreateAgentRuntimeProfileResponse = CreateAgentRuntimeProfileResponses[keyof CreateAgentRuntimeProfileResponses];
export type DeleteAgentRuntimeProfileData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        profileID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-runtime-profiles/{profileID}';
};
export type DeleteAgentRuntimeProfileErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type DeleteAgentRuntimeProfileError = DeleteAgentRuntimeProfileErrors[keyof DeleteAgentRuntimeProfileErrors];
export type DeleteAgentRuntimeProfileResponses = {
    /**
     * Runtime profile deleted; linked agents retain their last model settings
     */
    204: void;
};
export type DeleteAgentRuntimeProfileResponse = DeleteAgentRuntimeProfileResponses[keyof DeleteAgentRuntimeProfileResponses];
export type UpdateAgentRuntimeProfileData = {
    body: AgentRuntimeProfileInputWritable;
    path: {
        orgID: string;
        workspaceID: string;
        profileID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-runtime-profiles/{profileID}';
};
export type UpdateAgentRuntimeProfileErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type UpdateAgentRuntimeProfileError = UpdateAgentRuntimeProfileErrors[keyof UpdateAgentRuntimeProfileErrors];
export type UpdateAgentRuntimeProfileResponses = {
    /**
     * Runtime profile updated and applied to linked agents
     */
    200: AgentRuntimeProfile;
};
export type UpdateAgentRuntimeProfileResponse = UpdateAgentRuntimeProfileResponses[keyof UpdateAgentRuntimeProfileResponses];
export type ListExecutionProfilesData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/execution-profiles';
};
export type ListExecutionProfilesErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Image preparation unavailable for the selected source
     */
    503: Error;
};
export type ListExecutionProfilesError = ListExecutionProfilesErrors[keyof ListExecutionProfilesErrors];
export type ListExecutionProfilesResponses = {
    /**
     * Execution profile operation
     */
    200: Array<ExecutionProfile>;
};
export type ListExecutionProfilesResponse = ListExecutionProfilesResponses[keyof ListExecutionProfilesResponses];
export type CreateExecutionProfileData = {
    body: ExecutionProfileInput;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/execution-profiles';
};
export type CreateExecutionProfileErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Image preparation unavailable for the selected source
     */
    503: Error;
};
export type CreateExecutionProfileError = CreateExecutionProfileErrors[keyof CreateExecutionProfileErrors];
export type CreateExecutionProfileResponses = {
    /**
     * Execution profile operation
     */
    202: ExecutionProfile;
};
export type CreateExecutionProfileResponse = CreateExecutionProfileResponses[keyof CreateExecutionProfileResponses];
export type UpdateExecutionProfileData = {
    body: ExecutionProfileInput;
    path: {
        orgID: string;
        workspaceID: string;
        profileID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/execution-profiles/{profileID}';
};
export type UpdateExecutionProfileErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Image preparation unavailable for the selected source
     */
    503: Error;
};
export type UpdateExecutionProfileError = UpdateExecutionProfileErrors[keyof UpdateExecutionProfileErrors];
export type UpdateExecutionProfileResponses = {
    /**
     * Execution profile operation
     */
    202: ExecutionProfile;
};
export type UpdateExecutionProfileResponse = UpdateExecutionProfileResponses[keyof UpdateExecutionProfileResponses];
export type ListExecutionProfileBuildsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        profileID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/execution-profiles/{profileID}/builds';
};
export type ListExecutionProfileBuildsErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type ListExecutionProfileBuildsError = ListExecutionProfileBuildsErrors[keyof ListExecutionProfileBuildsErrors];
export type ListExecutionProfileBuildsResponses = {
    /**
     * Execution profile operation
     */
    200: Array<ExecutionProfileBuild>;
};
export type ListExecutionProfileBuildsResponse = ListExecutionProfileBuildsResponses[keyof ListExecutionProfileBuildsResponses];
export type ListCodingProvidersData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/coding-providers';
};
export type ListCodingProvidersErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
};
export type ListCodingProvidersError = ListCodingProvidersErrors[keyof ListCodingProvidersErrors];
export type ListCodingProvidersResponses = {
    /**
     * Coding provider catalog
     */
    200: Array<CodingProvider>;
};
export type ListCodingProvidersResponse = ListCodingProvidersResponses[keyof ListCodingProvidersResponses];
export type ListCodingIntegrationsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/coding-integrations';
};
export type ListCodingIntegrationsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type ListCodingIntegrationsError = ListCodingIntegrationsErrors[keyof ListCodingIntegrationsErrors];
export type ListCodingIntegrationsResponses = {
    /**
     * Workspace coding integrations
     */
    200: Array<CodingIntegration>;
};
export type ListCodingIntegrationsResponse = ListCodingIntegrationsResponses[keyof ListCodingIntegrationsResponses];
export type CreateCodingIntegrationData = {
    body: CodingIntegrationInputWritable;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/coding-integrations';
};
export type CreateCodingIntegrationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Coding provider rejected the connection or failed to respond
     */
    502: Error;
};
export type CreateCodingIntegrationError = CreateCodingIntegrationErrors[keyof CreateCodingIntegrationErrors];
export type CreateCodingIntegrationResponses = {
    /**
     * Coding integration created
     */
    201: CodingIntegration;
};
export type CreateCodingIntegrationResponse = CreateCodingIntegrationResponses[keyof CreateCodingIntegrationResponses];
export type DeleteCodingIntegrationData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        integrationID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/coding-integrations/{integrationID}';
};
export type DeleteCodingIntegrationErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type DeleteCodingIntegrationError = DeleteCodingIntegrationErrors[keyof DeleteCodingIntegrationErrors];
export type DeleteCodingIntegrationResponses = {
    /**
     * Coding integration deleted
     */
    204: void;
};
export type DeleteCodingIntegrationResponse = DeleteCodingIntegrationResponses[keyof DeleteCodingIntegrationResponses];
export type UpdateCodingIntegrationData = {
    body: CodingIntegrationInputWritable;
    path: {
        orgID: string;
        workspaceID: string;
        integrationID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/coding-integrations/{integrationID}';
};
export type UpdateCodingIntegrationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Coding provider rejected the connection or failed to respond
     */
    502: Error;
};
export type UpdateCodingIntegrationError = UpdateCodingIntegrationErrors[keyof UpdateCodingIntegrationErrors];
export type UpdateCodingIntegrationResponses = {
    /**
     * Coding integration updated
     */
    204: void;
};
export type UpdateCodingIntegrationResponse = UpdateCodingIntegrationResponses[keyof UpdateCodingIntegrationResponses];
export type ValidateCodingIntegrationData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        integrationID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/coding-integrations/{integrationID}/validate';
};
export type ValidateCodingIntegrationErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Coding provider rejected the connection or failed to respond
     */
    502: Error;
};
export type ValidateCodingIntegrationError = ValidateCodingIntegrationErrors[keyof ValidateCodingIntegrationErrors];
export type ValidateCodingIntegrationResponses = {
    /**
     * Saved connection validation succeeded
     */
    200: CodingIntegrationValidation;
};
export type ValidateCodingIntegrationResponse = ValidateCodingIntegrationResponses[keyof ValidateCodingIntegrationResponses];
export type BrowseCodingRepositoriesData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        integrationID: string;
    };
    query?: {
        page?: number;
        perPage?: number;
        /**
         * Filter provider repositories by name
         */
        search?: string;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/coding-integrations/{integrationID}/repositories';
};
export type BrowseCodingRepositoriesErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Coding provider rejected the connection or failed to respond
     */
    502: Error;
};
export type BrowseCodingRepositoriesError = BrowseCodingRepositoriesErrors[keyof BrowseCodingRepositoriesErrors];
export type BrowseCodingRepositoriesResponses = {
    /**
     * Provider repository page
     */
    200: CodingRepositoryPage;
};
export type BrowseCodingRepositoriesResponse = BrowseCodingRepositoriesResponses[keyof BrowseCodingRepositoriesResponses];
export type GetHealthData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/healthz';
};
export type GetHealthResponses = {
    /**
     * HTTP process is running
     */
    200: {
        status: 'ok';
    };
};
export type GetHealthResponse = GetHealthResponses[keyof GetHealthResponses];
export type StartLoginData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/auth/login';
};
export type GetAuthenticationMethodsData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/auth/methods';
};
export type GetAuthenticationMethodsResponses = {
    /**
     * Enabled authentication methods
     */
    200: {
        local: boolean;
        keycloak: boolean;
    };
};
export type GetAuthenticationMethodsResponse = GetAuthenticationMethodsResponses[keyof GetAuthenticationMethodsResponses];
export type LoginWithPasswordData = {
    body: {
        username: string;
        password: string;
    };
    path?: never;
    query?: never;
    url: '/auth/local/login';
};
export type LoginWithPasswordErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Login attempts are rate limited for this source IP
     */
    429: unknown;
};
export type LoginWithPasswordError = LoginWithPasswordErrors[keyof LoginWithPasswordErrors];
export type LoginWithPasswordResponses = {
    /**
     * Login succeeded and a session cookie was set
     */
    204: void;
};
export type LoginWithPasswordResponse = LoginWithPasswordResponses[keyof LoginWithPasswordResponses];
export type ProvisionLocalAccountData = {
    body: {
        username: string;
        email: string;
        password: string;
        role: 'owner' | 'admin' | 'member';
    };
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/accounts';
};
export type ProvisionLocalAccountErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type ProvisionLocalAccountError = ProvisionLocalAccountErrors[keyof ProvisionLocalAccountErrors];
export type ProvisionLocalAccountResponses = {
    /**
     * Account provisioned
     */
    201: unknown;
};
export type PromotePlatformAdminData = {
    body?: never;
    path: {
        userID: string;
    };
    query?: never;
    url: '/api/users/{userID}/platform-admin';
};
export type PromotePlatformAdminErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type PromotePlatformAdminError = PromotePlatformAdminErrors[keyof PromotePlatformAdminErrors];
export type PromotePlatformAdminResponses = {
    /**
     * User promoted to platform administrator
     */
    204: void;
};
export type PromotePlatformAdminResponse = PromotePlatformAdminResponses[keyof PromotePlatformAdminResponses];
export type GetPlatformAdminOverviewData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/platform-admin/overview';
};
export type GetPlatformAdminOverviewErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type GetPlatformAdminOverviewError = GetPlatformAdminOverviewErrors[keyof GetPlatformAdminOverviewErrors];
export type GetPlatformAdminOverviewResponses = {
    /**
     * Platform account and run counts
     */
    200: PlatformAdminOverview;
};
export type GetPlatformAdminOverviewResponse = GetPlatformAdminOverviewResponses[keyof GetPlatformAdminOverviewResponses];
export type GetPlatformRuntimeConfigurationData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/platform-admin/runtime-configuration';
};
export type GetPlatformRuntimeConfigurationErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type GetPlatformRuntimeConfigurationError = GetPlatformRuntimeConfigurationErrors[keyof GetPlatformRuntimeConfigurationErrors];
export type GetPlatformRuntimeConfigurationResponses = {
    /**
     * Read-only effective platform runtime configuration
     */
    200: PlatformRuntimeConfiguration;
};
export type GetPlatformRuntimeConfigurationResponse = GetPlatformRuntimeConfigurationResponses[keyof GetPlatformRuntimeConfigurationResponses];
export type CompleteLoginData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/auth/callback';
};
export type CompleteLoginErrors = {
    /**
     * Invalid login state
     */
    400: unknown;
    /**
     * Token exchange or validation failed
     */
    401: unknown;
};
export type LogoutData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/auth/logout';
};
export type LogoutResponses = {
    /**
     * Session cleared; when endSessionUrl is present the browser must visit it to end the identity provider session
     */
    200: {
        endSessionUrl?: string;
    };
};
export type LogoutResponse = LogoutResponses[keyof LogoutResponses];
export type GetCurrentUserData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/me';
};
export type GetCurrentUserErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetCurrentUserError = GetCurrentUserErrors[keyof GetCurrentUserErrors];
export type GetCurrentUserResponses = {
    /**
     * Internal user profile and organization memberships
     */
    200: CurrentUser;
};
export type GetCurrentUserResponse = GetCurrentUserResponses[keyof GetCurrentUserResponses];
export type ChangeLocalPasswordData = {
    body: {
        currentPassword: string;
        newPassword: string;
    };
    path?: never;
    query?: never;
    url: '/api/me/password';
};
export type ChangeLocalPasswordErrors = {
    /**
     * Invalid fields or current password is incorrect
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * User does not have a local password to change
     */
    409: unknown;
    /**
     * Internal server error
     */
    500: Error;
};
export type ChangeLocalPasswordError = ChangeLocalPasswordErrors[keyof ChangeLocalPasswordErrors];
export type ChangeLocalPasswordResponses = {
    /**
     * Local password changed
     */
    204: void;
};
export type ChangeLocalPasswordResponse = ChangeLocalPasswordResponses[keyof ChangeLocalPasswordResponses];
export type ListOrganizationsData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/organizations';
};
export type ListOrganizationsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListOrganizationsError = ListOrganizationsErrors[keyof ListOrganizationsErrors];
export type ListOrganizationsResponses = {
    /**
     * Organizations the user belongs to
     */
    200: Array<Organization>;
};
export type ListOrganizationsResponse = ListOrganizationsResponses[keyof ListOrganizationsResponses];
export type CreateOrganizationData = {
    body: NamedResource;
    path?: never;
    query?: never;
    url: '/api/organizations';
};
export type CreateOrganizationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateOrganizationError = CreateOrganizationErrors[keyof CreateOrganizationErrors];
export type CreateOrganizationResponses = {
    /**
     * Organization created; creator is Owner
     */
    201: Organization;
};
export type CreateOrganizationResponse = CreateOrganizationResponses[keyof CreateOrganizationResponses];
export type DeleteOrganizationData = {
    body?: never;
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}';
};
export type DeleteOrganizationErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteOrganizationError = DeleteOrganizationErrors[keyof DeleteOrganizationErrors];
export type DeleteOrganizationResponses = {
    /**
     * Organization deleted
     */
    204: void;
};
export type DeleteOrganizationResponse = DeleteOrganizationResponses[keyof DeleteOrganizationResponses];
export type GetOrganizationData = {
    body?: never;
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}';
};
export type GetOrganizationErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetOrganizationError = GetOrganizationErrors[keyof GetOrganizationErrors];
export type GetOrganizationResponses = {
    /**
     * Organization
     */
    200: Organization;
};
export type GetOrganizationResponse = GetOrganizationResponses[keyof GetOrganizationResponses];
export type UpdateOrganizationData = {
    body: NamedResource;
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}';
};
export type UpdateOrganizationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type UpdateOrganizationError = UpdateOrganizationErrors[keyof UpdateOrganizationErrors];
export type UpdateOrganizationResponses = {
    /**
     * Updated organization
     */
    200: Organization;
};
export type UpdateOrganizationResponse = UpdateOrganizationResponses[keyof UpdateOrganizationResponses];
export type ListOrganizationMembersData = {
    body?: never;
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/members';
};
export type ListOrganizationMembersErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListOrganizationMembersError = ListOrganizationMembersErrors[keyof ListOrganizationMembersErrors];
export type ListOrganizationMembersResponses = {
    /**
     * Organization members
     */
    200: Array<Membership>;
};
export type ListOrganizationMembersResponse = ListOrganizationMembersResponses[keyof ListOrganizationMembersResponses];
export type RemoveOrganizationMemberData = {
    body?: never;
    path: {
        orgID: string;
        userID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/members/{userID}';
};
export type RemoveOrganizationMemberErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type RemoveOrganizationMemberError = RemoveOrganizationMemberErrors[keyof RemoveOrganizationMemberErrors];
export type RemoveOrganizationMemberResponses = {
    /**
     * Membership removed
     */
    204: void;
};
export type RemoveOrganizationMemberResponse = RemoveOrganizationMemberResponses[keyof RemoveOrganizationMemberResponses];
export type SetOrganizationMemberData = {
    body: OrganizationRole;
    path: {
        orgID: string;
        userID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/members/{userID}';
};
export type SetOrganizationMemberErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type SetOrganizationMemberError = SetOrganizationMemberErrors[keyof SetOrganizationMemberErrors];
export type SetOrganizationMemberResponses = {
    /**
     * Membership updated
     */
    200: OperationStatus;
};
export type SetOrganizationMemberResponse = SetOrganizationMemberResponses[keyof SetOrganizationMemberResponses];
export type ListWorkspacesData = {
    body?: never;
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces';
};
export type ListWorkspacesErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListWorkspacesError = ListWorkspacesErrors[keyof ListWorkspacesErrors];
export type ListWorkspacesResponses = {
    /**
     * Workspaces accessible to the user
     */
    200: Array<Workspace>;
};
export type ListWorkspacesResponse = ListWorkspacesResponses[keyof ListWorkspacesResponses];
export type CreateWorkspaceData = {
    body: NamedResource;
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces';
};
export type CreateWorkspaceErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateWorkspaceError = CreateWorkspaceErrors[keyof CreateWorkspaceErrors];
export type CreateWorkspaceResponses = {
    /**
     * Workspace created
     */
    201: Workspace;
};
export type CreateWorkspaceResponse = CreateWorkspaceResponses[keyof CreateWorkspaceResponses];
export type DeleteWorkspaceData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}';
};
export type DeleteWorkspaceErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteWorkspaceError = DeleteWorkspaceErrors[keyof DeleteWorkspaceErrors];
export type DeleteWorkspaceResponses = {
    /**
     * Workspace deleted
     */
    204: void;
};
export type DeleteWorkspaceResponse = DeleteWorkspaceResponses[keyof DeleteWorkspaceResponses];
export type GetWorkspaceData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}';
};
export type GetWorkspaceErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetWorkspaceError = GetWorkspaceErrors[keyof GetWorkspaceErrors];
export type GetWorkspaceResponses = {
    /**
     * Workspace
     */
    200: Workspace;
};
export type GetWorkspaceResponse = GetWorkspaceResponses[keyof GetWorkspaceResponses];
export type UpdateWorkspaceData = {
    body: NamedResource;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}';
};
export type UpdateWorkspaceErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type UpdateWorkspaceError = UpdateWorkspaceErrors[keyof UpdateWorkspaceErrors];
export type UpdateWorkspaceResponses = {
    /**
     * Updated workspace
     */
    200: Workspace;
};
export type UpdateWorkspaceResponse = UpdateWorkspaceResponses[keyof UpdateWorkspaceResponses];
export type ListWorkspaceMembersData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/members';
};
export type ListWorkspaceMembersErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListWorkspaceMembersError = ListWorkspaceMembersErrors[keyof ListWorkspaceMembersErrors];
export type ListWorkspaceMembersResponses = {
    /**
     * Workspace members
     */
    200: Array<Membership>;
};
export type ListWorkspaceMembersResponse = ListWorkspaceMembersResponses[keyof ListWorkspaceMembersResponses];
export type GetWorkspaceHostMountsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/host-mounts';
};
export type GetWorkspaceHostMountsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetWorkspaceHostMountsError = GetWorkspaceHostMountsErrors[keyof GetWorkspaceHostMountsErrors];
export type GetWorkspaceHostMountsResponses = {
    /**
     * Workspace mounts and Docker availability
     */
    200: WorkspaceHostMountSettings;
};
export type GetWorkspaceHostMountsResponse = GetWorkspaceHostMountsResponses[keyof GetWorkspaceHostMountsResponses];
export type PutWorkspaceHostMountsData = {
    body: {
        mounts: Array<WorkspaceHostMount>;
    };
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/host-mounts';
};
export type PutWorkspaceHostMountsErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type PutWorkspaceHostMountsError = PutWorkspaceHostMountsErrors[keyof PutWorkspaceHostMountsErrors];
export type PutWorkspaceHostMountsResponses = {
    /**
     * Mounts updated
     */
    200: OperationStatus;
};
export type PutWorkspaceHostMountsResponse = PutWorkspaceHostMountsResponses[keyof PutWorkspaceHostMountsResponses];
export type ListWorkspaceEnvironmentData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/environment';
};
export type ListWorkspaceEnvironmentErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListWorkspaceEnvironmentError = ListWorkspaceEnvironmentErrors[keyof ListWorkspaceEnvironmentErrors];
export type ListWorkspaceEnvironmentResponses = {
    /**
     * Variables are returned with values; secrets return only their names and secret status
     */
    200: Array<WorkspaceEnvironmentValue>;
};
export type ListWorkspaceEnvironmentResponse = ListWorkspaceEnvironmentResponses[keyof ListWorkspaceEnvironmentResponses];
export type DeleteWorkspaceEnvironmentData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        name: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/environment/{name}';
};
export type DeleteWorkspaceEnvironmentErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteWorkspaceEnvironmentError = DeleteWorkspaceEnvironmentErrors[keyof DeleteWorkspaceEnvironmentErrors];
export type DeleteWorkspaceEnvironmentResponses = {
    /**
     * Value deleted
     */
    204: void;
};
export type DeleteWorkspaceEnvironmentResponse = DeleteWorkspaceEnvironmentResponses[keyof DeleteWorkspaceEnvironmentResponses];
export type PutWorkspaceEnvironmentData = {
    body: WorkspaceEnvironmentInput;
    path: {
        orgID: string;
        workspaceID: string;
        name: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/environment/{name}';
};
export type PutWorkspaceEnvironmentErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
    /**
     * Secret encryption key is unavailable
     */
    503: Error;
};
export type PutWorkspaceEnvironmentError = PutWorkspaceEnvironmentErrors[keyof PutWorkspaceEnvironmentErrors];
export type PutWorkspaceEnvironmentResponses = {
    /**
     * Value updated
     */
    200: OperationStatus;
};
export type PutWorkspaceEnvironmentResponse = PutWorkspaceEnvironmentResponses[keyof PutWorkspaceEnvironmentResponses];
export type RemoveWorkspaceMemberData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        userID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/members/{userID}';
};
export type RemoveWorkspaceMemberErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type RemoveWorkspaceMemberError = RemoveWorkspaceMemberErrors[keyof RemoveWorkspaceMemberErrors];
export type RemoveWorkspaceMemberResponses = {
    /**
     * Membership removed
     */
    204: void;
};
export type RemoveWorkspaceMemberResponse = RemoveWorkspaceMemberResponses[keyof RemoveWorkspaceMemberResponses];
export type SetWorkspaceMemberData = {
    body: WorkspaceRole;
    path: {
        orgID: string;
        workspaceID: string;
        userID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/members/{userID}';
};
export type SetWorkspaceMemberErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type SetWorkspaceMemberError = SetWorkspaceMemberErrors[keyof SetWorkspaceMemberErrors];
export type SetWorkspaceMemberResponses = {
    /**
     * Membership updated
     */
    200: OperationStatus;
};
export type SetWorkspaceMemberResponse = SetWorkspaceMemberResponses[keyof SetWorkspaceMemberResponses];
export type ListCodeRepositoriesData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/code-repositories';
};
export type ListCodeRepositoriesErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListCodeRepositoriesError = ListCodeRepositoriesErrors[keyof ListCodeRepositoriesErrors];
export type ListCodeRepositoriesResponses = {
    /**
     * Workspace code repositories
     */
    200: Array<CodeRepository>;
};
export type ListCodeRepositoriesResponse = ListCodeRepositoriesResponses[keyof ListCodeRepositoriesResponses];
export type CreateCodeRepositoryData = {
    body: CodeRepositoryCreate2;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/code-repositories';
};
export type CreateCodeRepositoryErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateCodeRepositoryError = CreateCodeRepositoryErrors[keyof CreateCodeRepositoryErrors];
export type CreateCodeRepositoryResponses = {
    /**
     * Code repository registered
     */
    201: CodeRepository;
};
export type CreateCodeRepositoryResponse = CreateCodeRepositoryResponses[keyof CreateCodeRepositoryResponses];
export type DeleteCodeRepositoryData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        repositoryID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/code-repositories/{repositoryID}';
};
export type DeleteCodeRepositoryErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteCodeRepositoryError = DeleteCodeRepositoryErrors[keyof DeleteCodeRepositoryErrors];
export type DeleteCodeRepositoryResponses = {
    /**
     * Code repository removed
     */
    204: void;
};
export type DeleteCodeRepositoryResponse = DeleteCodeRepositoryResponses[keyof DeleteCodeRepositoryResponses];
export type GetCodeRepositoryData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        repositoryID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/code-repositories/{repositoryID}';
};
export type GetCodeRepositoryErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetCodeRepositoryError = GetCodeRepositoryErrors[keyof GetCodeRepositoryErrors];
export type GetCodeRepositoryResponses = {
    /**
     * Registered code repository
     */
    200: CodeRepository;
};
export type GetCodeRepositoryResponse = GetCodeRepositoryResponses[keyof GetCodeRepositoryResponses];
export type CloneCodeRepositoryData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        repositoryID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/code-repositories/{repositoryID}/clone';
};
export type CloneCodeRepositoryErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CloneCodeRepositoryError = CloneCodeRepositoryErrors[keyof CloneCodeRepositoryErrors];
export type CloneCodeRepositoryResponses = {
    /**
     * Repository cloned
     */
    204: void;
};
export type CloneCodeRepositoryResponse = CloneCodeRepositoryResponses[keyof CloneCodeRepositoryResponses];
export type SyncCodeRepositoryData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        repositoryID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/code-repositories/{repositoryID}/sync';
};
export type SyncCodeRepositoryErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type SyncCodeRepositoryError = SyncCodeRepositoryErrors[keyof SyncCodeRepositoryErrors];
export type SyncCodeRepositoryResponses = {
    /**
     * Shared checkout synced to the registered repository default branch
     */
    204: void;
};
export type SyncCodeRepositoryResponse = SyncCodeRepositoryResponses[keyof SyncCodeRepositoryResponses];
export type ListTaskIntegrationsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/task-integrations';
};
export type ListTaskIntegrationsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListTaskIntegrationsError = ListTaskIntegrationsErrors[keyof ListTaskIntegrationsErrors];
export type ListTaskIntegrationsResponses = {
    /**
     * Configured task integrations
     */
    200: Array<TaskIntegration>;
};
export type ListTaskIntegrationsResponse = ListTaskIntegrationsResponses[keyof ListTaskIntegrationsResponses];
export type CreateTaskIntegrationData = {
    body: TaskIntegration2;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/task-integrations';
};
export type CreateTaskIntegrationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
    /**
     * Provider connectivity or credential validation failed
     */
    502: Error;
    /**
     * Integration credential encryption is not configured
     */
    503: Error;
};
export type CreateTaskIntegrationError = CreateTaskIntegrationErrors[keyof CreateTaskIntegrationErrors];
export type CreateTaskIntegrationResponses = {
    /**
     * Integration configured
     */
    201: TaskIntegration;
};
export type CreateTaskIntegrationResponse = CreateTaskIntegrationResponses[keyof CreateTaskIntegrationResponses];
export type ListTaskIntegrationProvidersData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/task-integration-providers';
};
export type ListTaskIntegrationProvidersErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListTaskIntegrationProvidersError = ListTaskIntegrationProvidersErrors[keyof ListTaskIntegrationProvidersErrors];
export type ListTaskIntegrationProvidersResponses = {
    /**
     * Available providers and their config schemas
     */
    200: Array<TaskIntegrationProvider>;
};
export type ListTaskIntegrationProvidersResponse = ListTaskIntegrationProvidersResponses[keyof ListTaskIntegrationProvidersResponses];
export type ValidateTaskIntegrationData = {
    body: TaskIntegration2;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/task-integrations/validate';
};
export type ValidateTaskIntegrationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
    /**
     * Provider connectivity or credential validation failed
     */
    502: Error;
};
export type ValidateTaskIntegrationError = ValidateTaskIntegrationErrors[keyof ValidateTaskIntegrationErrors];
export type ValidateTaskIntegrationResponses = {
    /**
     * Connectivity validated
     */
    200: OperationStatus;
};
export type ValidateTaskIntegrationResponse = ValidateTaskIntegrationResponses[keyof ValidateTaskIntegrationResponses];
export type DeleteTaskIntegrationData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        integrationID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/task-integrations/{integrationID}';
};
export type DeleteTaskIntegrationErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteTaskIntegrationError = DeleteTaskIntegrationErrors[keyof DeleteTaskIntegrationErrors];
export type DeleteTaskIntegrationResponses = {
    /**
     * Integration deleted
     */
    204: void;
};
export type DeleteTaskIntegrationResponse = DeleteTaskIntegrationResponses[keyof DeleteTaskIntegrationResponses];
export type UpdateTaskIntegrationData = {
    body: TaskIntegration2;
    path: {
        orgID: string;
        workspaceID: string;
        integrationID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/task-integrations/{integrationID}';
};
export type UpdateTaskIntegrationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
    /**
     * Provider connectivity or credential validation failed
     */
    502: Error;
    /**
     * Integration credential encryption is not configured
     */
    503: Error;
};
export type UpdateTaskIntegrationError = UpdateTaskIntegrationErrors[keyof UpdateTaskIntegrationErrors];
export type UpdateTaskIntegrationResponses = {
    /**
     * Integration updated
     */
    200: TaskIntegration;
};
export type UpdateTaskIntegrationResponse = UpdateTaskIntegrationResponses[keyof UpdateTaskIntegrationResponses];
export type SyncTaskIntegrationNowData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        integrationID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/task-integrations/{integrationID}/sync';
};
export type SyncTaskIntegrationNowErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type SyncTaskIntegrationNowError = SyncTaskIntegrationNowErrors[keyof SyncTaskIntegrationNowErrors];
export type SyncTaskIntegrationNowResponses = {
    /**
     * Synchronization completed
     */
    204: void;
};
export type SyncTaskIntegrationNowResponse = SyncTaskIntegrationNowResponses[keyof SyncTaskIntegrationNowResponses];
export type ListMcpServersData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/mcp-servers';
};
export type ListMcpServersErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListMcpServersError = ListMcpServersErrors[keyof ListMcpServersErrors];
export type ListMcpServersResponses = {
    /**
     * Workspace MCP servers
     */
    200: Array<McpServer>;
};
export type ListMcpServersResponse = ListMcpServersResponses[keyof ListMcpServersResponses];
export type CreateMcpServerData = {
    body: McpServerInput;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/mcp-servers';
};
export type CreateMcpServerErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
    /**
     * MCP credential encryption is not configured
     */
    503: Error;
};
export type CreateMcpServerError = CreateMcpServerErrors[keyof CreateMcpServerErrors];
export type CreateMcpServerResponses = {
    /**
     * MCP server created
     */
    201: McpServer;
};
export type CreateMcpServerResponse = CreateMcpServerResponses[keyof CreateMcpServerResponses];
export type DeleteMcpServerData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        serverID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/mcp-servers/{serverID}';
};
export type DeleteMcpServerErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteMcpServerError = DeleteMcpServerErrors[keyof DeleteMcpServerErrors];
export type DeleteMcpServerResponses = {
    /**
     * MCP server deleted and removed from agent selections
     */
    204: void;
};
export type DeleteMcpServerResponse = DeleteMcpServerResponses[keyof DeleteMcpServerResponses];
export type UpdateMcpServerData = {
    body: McpServerInput;
    path: {
        orgID: string;
        workspaceID: string;
        serverID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/mcp-servers/{serverID}';
};
export type UpdateMcpServerErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
    /**
     * MCP credential encryption is not configured
     */
    503: Error;
};
export type UpdateMcpServerError = UpdateMcpServerErrors[keyof UpdateMcpServerErrors];
export type UpdateMcpServerResponses = {
    /**
     * MCP server updated; omitted headers preserve existing credentials
     */
    200: McpServer;
};
export type UpdateMcpServerResponse = UpdateMcpServerResponses[keyof UpdateMcpServerResponses];
export type ListAgentsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agents';
};
export type ListAgentsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListAgentsError = ListAgentsErrors[keyof ListAgentsErrors];
export type ListAgentsResponses = {
    /**
     * Workspace agents
     */
    200: Array<Agent>;
};
export type ListAgentsResponse = ListAgentsResponses[keyof ListAgentsResponses];
export type CreateAgentData = {
    body: AgentDefinition;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agents';
};
export type CreateAgentErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateAgentError = CreateAgentErrors[keyof CreateAgentErrors];
export type CreateAgentResponses = {
    /**
     * Agent created
     */
    201: Agent;
};
export type CreateAgentResponse = CreateAgentResponses[keyof CreateAgentResponses];
export type DeleteAgentData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        agentID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agents/{agentID}';
};
export type DeleteAgentErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteAgentError = DeleteAgentErrors[keyof DeleteAgentErrors];
export type DeleteAgentResponses = {
    /**
     * Agent deleted
     */
    204: void;
};
export type DeleteAgentResponse = DeleteAgentResponses[keyof DeleteAgentResponses];
export type GetAgentData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        agentID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agents/{agentID}';
};
export type GetAgentErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetAgentError = GetAgentErrors[keyof GetAgentErrors];
export type GetAgentResponses = {
    /**
     * Agent definition
     */
    200: Agent;
};
export type GetAgentResponse = GetAgentResponses[keyof GetAgentResponses];
export type UpdateAgentData = {
    body: AgentDefinition;
    path: {
        orgID: string;
        workspaceID: string;
        agentID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agents/{agentID}';
};
export type UpdateAgentErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type UpdateAgentError = UpdateAgentErrors[keyof UpdateAgentErrors];
export type UpdateAgentResponses = {
    /**
     * Agent updated
     */
    200: Agent;
};
export type UpdateAgentResponse = UpdateAgentResponses[keyof UpdateAgentResponses];
export type ListWorkspaceWorkflowsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflows';
};
export type ListWorkspaceWorkflowsErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type ListWorkspaceWorkflowsError = ListWorkspaceWorkflowsErrors[keyof ListWorkspaceWorkflowsErrors];
export type ListWorkspaceWorkflowsResponses = {
    /**
     * Workspace workflows
     */
    200: Array<WorkspaceWorkflow>;
};
export type ListWorkspaceWorkflowsResponse = ListWorkspaceWorkflowsResponses[keyof ListWorkspaceWorkflowsResponses];
export type CreateWorkspaceWorkflowData = {
    body: WorkflowInput;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflows';
};
export type CreateWorkspaceWorkflowErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type CreateWorkspaceWorkflowError = CreateWorkspaceWorkflowErrors[keyof CreateWorkspaceWorkflowErrors];
export type CreateWorkspaceWorkflowResponses = {
    /**
     * Created workflow
     */
    201: WorkspaceWorkflow;
};
export type CreateWorkspaceWorkflowResponse = CreateWorkspaceWorkflowResponses[keyof CreateWorkspaceWorkflowResponses];
export type DeleteWorkspaceWorkflowData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        workflowID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflows/{workflowID}';
};
export type DeleteWorkspaceWorkflowErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type DeleteWorkspaceWorkflowError = DeleteWorkspaceWorkflowErrors[keyof DeleteWorkspaceWorkflowErrors];
export type DeleteWorkspaceWorkflowResponses = {
    /**
     * Workflow deleted
     */
    204: void;
};
export type DeleteWorkspaceWorkflowResponse = DeleteWorkspaceWorkflowResponses[keyof DeleteWorkspaceWorkflowResponses];
export type GetWorkspaceWorkflowData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        workflowID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflows/{workflowID}';
};
export type GetWorkspaceWorkflowErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type GetWorkspaceWorkflowError = GetWorkspaceWorkflowErrors[keyof GetWorkspaceWorkflowErrors];
export type GetWorkspaceWorkflowResponses = {
    /**
     * Ordered workspace workflow
     */
    200: WorkspaceWorkflow;
};
export type GetWorkspaceWorkflowResponse = GetWorkspaceWorkflowResponses[keyof GetWorkspaceWorkflowResponses];
export type SaveWorkspaceWorkflowData = {
    body: WorkspaceWorkflow;
    path: {
        orgID: string;
        workspaceID: string;
        workflowID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/workflows/{workflowID}';
};
export type SaveWorkspaceWorkflowErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type SaveWorkspaceWorkflowError = SaveWorkspaceWorkflowErrors[keyof SaveWorkspaceWorkflowErrors];
export type SaveWorkspaceWorkflowResponses = {
    /**
     * Saved workflow with incremented version
     */
    200: WorkspaceWorkflow;
};
export type SaveWorkspaceWorkflowResponse = SaveWorkspaceWorkflowResponses[keyof SaveWorkspaceWorkflowResponses];
export type TransitionTaskData = {
    body: TaskTransition;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/transitions';
};
export type TransitionTaskErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type TransitionTaskError = TransitionTaskErrors[keyof TransitionTaskErrors];
export type TransitionTaskResponses = {
    /**
     * Task after the transition; any execution start is durably queued
     */
    200: Task;
};
export type TransitionTaskResponse = TransitionTaskResponses[keyof TransitionTaskResponses];
export type ListTasksData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks';
};
export type ListTasksErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListTasksError = ListTasksErrors[keyof ListTasksErrors];
export type ListTasksResponses = {
    /**
     * Workspace tasks
     */
    200: Array<Task>;
};
export type ListTasksResponse = ListTasksResponses[keyof ListTasksResponses];
export type CreateTaskData = {
    body: TaskInput;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks';
};
export type CreateTaskErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateTaskError = CreateTaskErrors[keyof CreateTaskErrors];
export type CreateTaskResponses = {
    /**
     * Created task
     */
    201: Task;
};
export type CreateTaskResponse = CreateTaskResponses[keyof CreateTaskResponses];
export type GetTaskData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}';
};
export type GetTaskErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetTaskError = GetTaskErrors[keyof GetTaskErrors];
export type GetTaskResponses = {
    /**
     * Task
     */
    200: Task;
};
export type GetTaskResponse = GetTaskResponses[keyof GetTaskResponses];
export type UpdateTaskData = {
    body: TaskInput;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}';
};
export type UpdateTaskErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
    /**
     * Internal server error
     */
    500: Error;
    /**
     * Task was moved to in_progress but agent dispatch failed
     */
    502: Error;
};
export type UpdateTaskError = UpdateTaskErrors[keyof UpdateTaskErrors];
export type UpdateTaskResponses = {
    /**
     * Updated task
     */
    200: Task;
};
export type UpdateTaskResponse = UpdateTaskResponses[keyof UpdateTaskResponses];
export type ListTaskRunsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/runs';
};
export type ListTaskRunsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Run history unavailable
     */
    503: Error;
};
export type ListTaskRunsError = ListTaskRunsErrors[keyof ListTaskRunsErrors];
export type ListTaskRunsResponses = {
    /**
     * Task run history
     */
    200: Array<TaskRun>;
};
export type ListTaskRunsResponse = ListTaskRunsResponses[keyof ListTaskRunsResponses];
export type ListTaskRunEventsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        runID: string;
    };
    query?: {
        afterSequence?: number;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/runs/{runID}/events';
};
export type ListTaskRunEventsErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type ListTaskRunEventsError = ListTaskRunEventsErrors[keyof ListTaskRunEventsErrors];
export type ListTaskRunEventsResponses = {
    /**
     * Ordered run activity
     */
    200: Array<TaskRunEvent>;
};
export type ListTaskRunEventsResponse = ListTaskRunEventsResponses[keyof ListTaskRunEventsResponses];
export type SendTaskRunPromptData = {
    body: {
        commandId: string;
        text: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/runs/{runID}/prompts';
};
export type SendTaskRunPromptErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type SendTaskRunPromptError = SendTaskRunPromptErrors[keyof SendTaskRunPromptErrors];
export type SendTaskRunPromptResponses = {
    /**
     * Prompt accepted
     */
    202: {
        commandId: string;
    };
};
export type SendTaskRunPromptResponse = SendTaskRunPromptResponses[keyof SendTaskRunPromptResponses];
export type CancelTaskRunPromptData = {
    body: {
        commandId: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/runs/{runID}/cancel';
};
export type CancelTaskRunPromptErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type CancelTaskRunPromptError = CancelTaskRunPromptErrors[keyof CancelTaskRunPromptErrors];
export type CancelTaskRunPromptResponses = {
    /**
     * Cancellation accepted
     */
    202: unknown;
};
export type RespondTaskRunPermissionData = {
    body: {
        requestId: string;
        sessionId: string;
        optionId: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/runs/{runID}/permissions/respond';
};
export type RespondTaskRunPermissionErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type RespondTaskRunPermissionError = RespondTaskRunPermissionErrors[keyof RespondTaskRunPermissionErrors];
export type RespondTaskRunPermissionResponses = {
    /**
     * Permission response accepted
     */
    202: unknown;
};
export type ListDirectAgentConversationsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations';
};
export type ListDirectAgentConversationsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
};
export type ListDirectAgentConversationsError = ListDirectAgentConversationsErrors[keyof ListDirectAgentConversationsErrors];
export type ListDirectAgentConversationsResponses = {
    /**
     * Direct conversations
     */
    200: Array<DirectAgentConversation>;
};
export type ListDirectAgentConversationsResponse = ListDirectAgentConversationsResponses[keyof ListDirectAgentConversationsResponses];
export type CreateDirectAgentConversationData = {
    body: {
        agentId: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations';
};
export type CreateDirectAgentConversationErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type CreateDirectAgentConversationError = CreateDirectAgentConversationErrors[keyof CreateDirectAgentConversationErrors];
export type CreateDirectAgentConversationResponses = {
    /**
     * Conversation created and agent session started
     */
    201: DirectAgentConversation;
};
export type CreateDirectAgentConversationResponse = CreateDirectAgentConversationResponses[keyof CreateDirectAgentConversationResponses];
export type ListDirectAgentConversationRunsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}/runs';
};
export type ListDirectAgentConversationRunsErrors = {
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type ListDirectAgentConversationRunsError = ListDirectAgentConversationRunsErrors[keyof ListDirectAgentConversationRunsErrors];
export type ListDirectAgentConversationRunsResponses = {
    /**
     * Conversation run history
     */
    200: Array<TaskRun>;
};
export type ListDirectAgentConversationRunsResponse = ListDirectAgentConversationRunsResponses[keyof ListDirectAgentConversationRunsResponses];
export type DeleteDirectAgentConversationData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}';
};
export type DeleteDirectAgentConversationErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * The conversation still has an active or closing run
     */
    409: Error;
};
export type DeleteDirectAgentConversationError = DeleteDirectAgentConversationErrors[keyof DeleteDirectAgentConversationErrors];
export type DeleteDirectAgentConversationResponses = {
    /**
     * Conversation and saved run history deleted
     */
    204: void;
};
export type DeleteDirectAgentConversationResponse = DeleteDirectAgentConversationResponses[keyof DeleteDirectAgentConversationResponses];
export type ListDirectAgentConversationEventsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
        runID: string;
    };
    query?: {
        afterSequence?: number;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}/runs/{runID}/events';
};
export type ListDirectAgentConversationEventsErrors = {
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type ListDirectAgentConversationEventsError = ListDirectAgentConversationEventsErrors[keyof ListDirectAgentConversationEventsErrors];
export type ListDirectAgentConversationEventsResponses = {
    /**
     * Ordered run activity
     */
    200: Array<TaskRunEvent>;
};
export type ListDirectAgentConversationEventsResponse = ListDirectAgentConversationEventsResponses[keyof ListDirectAgentConversationEventsResponses];
export type SendDirectAgentConversationPromptData = {
    body: {
        commandId: string;
        text: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}/runs/{runID}/prompts';
};
export type SendDirectAgentConversationPromptErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type SendDirectAgentConversationPromptError = SendDirectAgentConversationPromptErrors[keyof SendDirectAgentConversationPromptErrors];
export type SendDirectAgentConversationPromptResponses = {
    /**
     * Prompt accepted
     */
    202: unknown;
};
export type CancelDirectAgentConversationPromptData = {
    body: {
        commandId: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}/runs/{runID}/cancel';
};
export type CancelDirectAgentConversationPromptErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type CancelDirectAgentConversationPromptError = CancelDirectAgentConversationPromptErrors[keyof CancelDirectAgentConversationPromptErrors];
export type CancelDirectAgentConversationPromptResponses = {
    /**
     * Cancellation accepted
     */
    202: unknown;
};
export type ResumeDirectAgentConversationQueueData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}/runs/{runID}/queue/resume';
};
export type ResumeDirectAgentConversationQueueErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type ResumeDirectAgentConversationQueueError = ResumeDirectAgentConversationQueueErrors[keyof ResumeDirectAgentConversationQueueErrors];
export type ResumeDirectAgentConversationQueueResponses = {
    /**
     * Queue resumed
     */
    202: unknown;
};
export type DiscardDirectAgentConversationQueueData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}/runs/{runID}/queue/discard';
};
export type DiscardDirectAgentConversationQueueErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type DiscardDirectAgentConversationQueueError = DiscardDirectAgentConversationQueueErrors[keyof DiscardDirectAgentConversationQueueErrors];
export type DiscardDirectAgentConversationQueueResponses = {
    /**
     * Queued prompts discarded
     */
    202: unknown;
};
export type RespondDirectAgentConversationPermissionData = {
    body: {
        requestId: string;
        sessionId: string;
        optionId: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}/runs/{runID}/permissions/respond';
};
export type RespondDirectAgentConversationPermissionErrors = {
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
};
export type RespondDirectAgentConversationPermissionError = RespondDirectAgentConversationPermissionErrors[keyof RespondDirectAgentConversationPermissionErrors];
export type RespondDirectAgentConversationPermissionResponses = {
    /**
     * Permission response accepted
     */
    202: unknown;
};
export type ListTaskArtifactsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/artifacts';
};
export type ListTaskArtifactsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListTaskArtifactsError = ListTaskArtifactsErrors[keyof ListTaskArtifactsErrors];
export type ListTaskArtifactsResponses = {
    /**
     * Artifact revisions
     */
    200: Array<ArtifactRevision>;
};
export type ListTaskArtifactsResponse = ListTaskArtifactsResponses[keyof ListTaskArtifactsResponses];
export type ListArtifactRevisionsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        artifactID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/artifacts/{artifactID}/revisions';
};
export type ListArtifactRevisionsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListArtifactRevisionsError = ListArtifactRevisionsErrors[keyof ListArtifactRevisionsErrors];
export type ListArtifactRevisionsResponses = {
    /**
     * Artifact revisions
     */
    200: Array<ArtifactRevision>;
};
export type ListArtifactRevisionsResponse = ListArtifactRevisionsResponses[keyof ListArtifactRevisionsResponses];
export type ListTaskCommentsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/comments';
};
export type ListTaskCommentsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListTaskCommentsError = ListTaskCommentsErrors[keyof ListTaskCommentsErrors];
export type ListTaskCommentsResponses = {
    /**
     * Task comments
     */
    200: Array<TaskComment>;
};
export type ListTaskCommentsResponse = ListTaskCommentsResponses[keyof ListTaskCommentsResponses];
export type CreateTaskCommentData = {
    body: {
        body: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/comments';
};
export type CreateTaskCommentErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateTaskCommentError = CreateTaskCommentErrors[keyof CreateTaskCommentErrors];
export type CreateTaskCommentResponses = {
    /**
     * Created comment
     */
    201: TaskComment;
};
export type CreateTaskCommentResponse = CreateTaskCommentResponses[keyof CreateTaskCommentResponses];
export type ListGlobalSkillsData = {
    body?: never;
    path?: never;
    query?: never;
    url: '/api/skills';
};
export type ListGlobalSkillsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListGlobalSkillsError = ListGlobalSkillsErrors[keyof ListGlobalSkillsErrors];
export type ListGlobalSkillsResponses = {
    /**
     * Global skills
     */
    200: Skills;
};
export type ListGlobalSkillsResponse = ListGlobalSkillsResponses[keyof ListGlobalSkillsResponses];
export type CreateGlobalSkillData = {
    body: SkillInput;
    path?: never;
    query?: never;
    url: '/api/skills';
};
export type CreateGlobalSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateGlobalSkillError = CreateGlobalSkillErrors[keyof CreateGlobalSkillErrors];
export type CreateGlobalSkillResponses = {
    /**
     * Created skill
     */
    201: Skill;
};
export type CreateGlobalSkillResponse = CreateGlobalSkillResponses[keyof CreateGlobalSkillResponses];
export type DeleteGlobalSkillData = {
    body?: never;
    path: {
        skillID: string;
    };
    query?: never;
    url: '/api/skills/{skillID}';
};
export type DeleteGlobalSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteGlobalSkillError = DeleteGlobalSkillErrors[keyof DeleteGlobalSkillErrors];
export type DeleteGlobalSkillResponses = {
    /**
     * Deleted skill
     */
    204: void;
};
export type DeleteGlobalSkillResponse = DeleteGlobalSkillResponses[keyof DeleteGlobalSkillResponses];
export type GetGlobalSkillData = {
    body?: never;
    path: {
        skillID: string;
    };
    query?: never;
    url: '/api/skills/{skillID}';
};
export type GetGlobalSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetGlobalSkillError = GetGlobalSkillErrors[keyof GetGlobalSkillErrors];
export type GetGlobalSkillResponses = {
    /**
     * Skill
     */
    200: Skill;
};
export type GetGlobalSkillResponse = GetGlobalSkillResponses[keyof GetGlobalSkillResponses];
export type UpdateGlobalSkillData = {
    body: SkillInput;
    path: {
        skillID: string;
    };
    query?: never;
    url: '/api/skills/{skillID}';
};
export type UpdateGlobalSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type UpdateGlobalSkillError = UpdateGlobalSkillErrors[keyof UpdateGlobalSkillErrors];
export type UpdateGlobalSkillResponses = {
    /**
     * Updated skill
     */
    200: Skill;
};
export type UpdateGlobalSkillResponse = UpdateGlobalSkillResponses[keyof UpdateGlobalSkillResponses];
export type ListOrganizationSkillsData = {
    body?: never;
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/skills';
};
export type ListOrganizationSkillsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListOrganizationSkillsError = ListOrganizationSkillsErrors[keyof ListOrganizationSkillsErrors];
export type ListOrganizationSkillsResponses = {
    /**
     * Organization skills
     */
    200: Skills;
};
export type ListOrganizationSkillsResponse = ListOrganizationSkillsResponses[keyof ListOrganizationSkillsResponses];
export type CreateOrganizationSkillData = {
    body: SkillInput;
    path: {
        orgID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/skills';
};
export type CreateOrganizationSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateOrganizationSkillError = CreateOrganizationSkillErrors[keyof CreateOrganizationSkillErrors];
export type CreateOrganizationSkillResponses = {
    /**
     * Created skill
     */
    201: Skill;
};
export type CreateOrganizationSkillResponse = CreateOrganizationSkillResponses[keyof CreateOrganizationSkillResponses];
export type DeleteOrganizationSkillData = {
    body?: never;
    path: {
        orgID: string;
        skillID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/skills/{skillID}';
};
export type DeleteOrganizationSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteOrganizationSkillError = DeleteOrganizationSkillErrors[keyof DeleteOrganizationSkillErrors];
export type DeleteOrganizationSkillResponses = {
    /**
     * Deleted skill
     */
    204: void;
};
export type DeleteOrganizationSkillResponse = DeleteOrganizationSkillResponses[keyof DeleteOrganizationSkillResponses];
export type GetOrganizationSkillData = {
    body?: never;
    path: {
        orgID: string;
        skillID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/skills/{skillID}';
};
export type GetOrganizationSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetOrganizationSkillError = GetOrganizationSkillErrors[keyof GetOrganizationSkillErrors];
export type GetOrganizationSkillResponses = {
    /**
     * Skill
     */
    200: Skill;
};
export type GetOrganizationSkillResponse = GetOrganizationSkillResponses[keyof GetOrganizationSkillResponses];
export type UpdateOrganizationSkillData = {
    body: SkillInput;
    path: {
        orgID: string;
        skillID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/skills/{skillID}';
};
export type UpdateOrganizationSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type UpdateOrganizationSkillError = UpdateOrganizationSkillErrors[keyof UpdateOrganizationSkillErrors];
export type UpdateOrganizationSkillResponses = {
    /**
     * Updated skill
     */
    200: Skill;
};
export type UpdateOrganizationSkillResponse = UpdateOrganizationSkillResponses[keyof UpdateOrganizationSkillResponses];
export type ListWorkspaceSkillsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/skills';
};
export type ListWorkspaceSkillsErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type ListWorkspaceSkillsError = ListWorkspaceSkillsErrors[keyof ListWorkspaceSkillsErrors];
export type ListWorkspaceSkillsResponses = {
    /**
     * Skills visible in workspace
     */
    200: Skills;
};
export type ListWorkspaceSkillsResponse = ListWorkspaceSkillsResponses[keyof ListWorkspaceSkillsResponses];
export type CreateWorkspaceSkillData = {
    body: SkillInput;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/skills';
};
export type CreateWorkspaceSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type CreateWorkspaceSkillError = CreateWorkspaceSkillErrors[keyof CreateWorkspaceSkillErrors];
export type CreateWorkspaceSkillResponses = {
    /**
     * Created skill
     */
    201: Skill;
};
export type CreateWorkspaceSkillResponse = CreateWorkspaceSkillResponses[keyof CreateWorkspaceSkillResponses];
export type DeleteWorkspaceSkillData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        skillID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/skills/{skillID}';
};
export type DeleteWorkspaceSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type DeleteWorkspaceSkillError = DeleteWorkspaceSkillErrors[keyof DeleteWorkspaceSkillErrors];
export type DeleteWorkspaceSkillResponses = {
    /**
     * Deleted skill
     */
    204: void;
};
export type DeleteWorkspaceSkillResponse = DeleteWorkspaceSkillResponses[keyof DeleteWorkspaceSkillResponses];
export type GetWorkspaceSkillData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        skillID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/skills/{skillID}';
};
export type GetWorkspaceSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type GetWorkspaceSkillError = GetWorkspaceSkillErrors[keyof GetWorkspaceSkillErrors];
export type GetWorkspaceSkillResponses = {
    /**
     * Skill
     */
    200: Skill;
};
export type GetWorkspaceSkillResponse = GetWorkspaceSkillResponses[keyof GetWorkspaceSkillResponses];
export type UpdateWorkspaceSkillData = {
    body: SkillInput;
    path: {
        orgID: string;
        workspaceID: string;
        skillID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/skills/{skillID}';
};
export type UpdateWorkspaceSkillErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Internal server error
     */
    500: Error;
};
export type UpdateWorkspaceSkillError = UpdateWorkspaceSkillErrors[keyof UpdateWorkspaceSkillErrors];
export type UpdateWorkspaceSkillResponses = {
    /**
     * Updated skill
     */
    200: Skill;
};
export type UpdateWorkspaceSkillResponse = UpdateWorkspaceSkillResponses[keyof UpdateWorkspaceSkillResponses];
export type ResumeTaskRunQueueData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/runs/{runID}/queue/resume';
};
export type ResumeTaskRunQueueErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Queue unavailable
     */
    409: Error;
};
export type ResumeTaskRunQueueError = ResumeTaskRunQueueErrors[keyof ResumeTaskRunQueueErrors];
export type ResumeTaskRunQueueResponses = {
    /**
     * Queue updated
     */
    200: unknown;
};
export type DiscardTaskRunQueueData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        runID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/runs/{runID}/queue/discard';
};
export type DiscardTaskRunQueueErrors = {
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Resource is absent or inaccessible
     */
    404: Error;
    /**
     * Queue unavailable
     */
    409: Error;
};
export type DiscardTaskRunQueueError = DiscardTaskRunQueueErrors[keyof DiscardTaskRunQueueErrors];
export type DiscardTaskRunQueueResponses = {
    /**
     * Queue updated
     */
    200: unknown;
};
export type RespondTaskRunQuestionData = {
    body: QuestionResponseRequest;
    path: {
        orgID: string;
        workspaceID: string;
        taskID: string;
        runID: string;
        questionID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/runs/{runID}/questions/{questionID}/respond';
};
export type RespondTaskRunQuestionErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type RespondTaskRunQuestionError = RespondTaskRunQuestionErrors[keyof RespondTaskRunQuestionErrors];
export type RespondTaskRunQuestionResponses = {
    /**
     * Answer durably recorded; runtime consumption is not implied
     */
    200: unknown;
};
export type RespondDirectAgentConversationQuestionData = {
    body: QuestionResponseRequest;
    path: {
        orgID: string;
        workspaceID: string;
        conversationID: string;
        runID: string;
        questionID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/agent-conversations/{conversationID}/runs/{runID}/questions/{questionID}/respond';
};
export type RespondDirectAgentConversationQuestionErrors = {
    /**
     * Request body or role is invalid
     */
    400: Error;
    /**
     * Missing or invalid credentials
     */
    401: Error;
    /**
     * Insufficient role permissions
     */
    403: Error;
    /**
     * Operation conflicts with an existing resource or invariant
     */
    409: Error;
};
export type RespondDirectAgentConversationQuestionError = RespondDirectAgentConversationQuestionErrors[keyof RespondDirectAgentConversationQuestionErrors];
export type RespondDirectAgentConversationQuestionResponses = {
    /**
     * Answer durably recorded; runtime consumption is not implied
     */
    200: unknown;
};
export type ListScheduledJobsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs';
};
export type ListScheduledJobsErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type ListScheduledJobsResponses = {
    /**
     * Success
     */
    200: Array<ScheduledJob>;
};
export type ListScheduledJobsResponse = ListScheduledJobsResponses[keyof ListScheduledJobsResponses];
export type CreateScheduledJobData = {
    body: {
        commandId: string;
        revision: number;
        input: ScheduledJobInput;
    };
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs';
};
export type CreateScheduledJobErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type CreateScheduledJobResponses = {
    /**
     * Success
     */
    200: ScheduledJob;
};
export type CreateScheduledJobResponse = CreateScheduledJobResponses[keyof CreateScheduledJobResponses];
export type PreviewJobScheduleData = {
    body: JobSchedule;
    path: {
        orgID: string;
        workspaceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/preview';
};
export type PreviewJobScheduleErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type PreviewJobScheduleResponses = {
    /**
     * Success
     */
    200: Array<string>;
};
export type PreviewJobScheduleResponse = PreviewJobScheduleResponses[keyof PreviewJobScheduleResponses];
export type GetScheduledJobData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}';
};
export type GetScheduledJobErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type GetScheduledJobResponses = {
    /**
     * Success
     */
    200: ScheduledJob;
};
export type GetScheduledJobResponse = GetScheduledJobResponses[keyof GetScheduledJobResponses];
export type UpdateScheduledJobData = {
    body: {
        revision: number;
        input: ScheduledJobInput;
    };
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}';
};
export type UpdateScheduledJobErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type UpdateScheduledJobResponses = {
    /**
     * Success
     */
    200: ScheduledJob;
};
export type UpdateScheduledJobResponse = UpdateScheduledJobResponses[keyof UpdateScheduledJobResponses];
export type ListScheduledJobRunsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
    };
    query?: {
        offset?: number;
        limit?: number;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}/runs';
};
export type ListScheduledJobRunsErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type ListScheduledJobRunsResponses = {
    /**
     * Success
     */
    200: Array<ScheduledJobRun>;
};
export type ListScheduledJobRunsResponse = ListScheduledJobRunsResponses[keyof ListScheduledJobRunsResponses];
export type RunScheduledJobData = {
    body: {
        commandId: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}/runs';
};
export type RunScheduledJobErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type RunScheduledJobResponses = {
    /**
     * Success
     */
    202: ScheduledJobRun;
};
export type RunScheduledJobResponse = RunScheduledJobResponses[keyof RunScheduledJobResponses];
export type GetScheduledJobRunData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
        occurrenceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}/runs/{occurrenceID}';
};
export type GetScheduledJobRunErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type GetScheduledJobRunResponses = {
    /**
     * Success
     */
    200: ScheduledJobRun;
};
export type GetScheduledJobRunResponse = GetScheduledJobRunResponses[keyof GetScheduledJobRunResponses];
export type ListScheduledJobRunEventsData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
        occurrenceID: string;
    };
    query?: {
        afterSequence?: number;
    };
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}/runs/{occurrenceID}/events';
};
export type ListScheduledJobRunEventsErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type ListScheduledJobRunEventsResponses = {
    /**
     * Success
     */
    200: Array<TaskRunEvent>;
};
export type ListScheduledJobRunEventsResponse = ListScheduledJobRunEventsResponses[keyof ListScheduledJobRunEventsResponses];
export type CancelScheduledJobRunData = {
    body?: never;
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
        occurrenceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}/runs/{occurrenceID}/cancel';
};
export type CancelScheduledJobRunErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type CancelScheduledJobRunResponses = {
    /**
     * Success
     */
    202: unknown;
};
export type RespondScheduledJobPermissionData = {
    body: {
        requestId: string;
        sessionId: string;
        optionId: string;
    };
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
        occurrenceID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}/runs/{occurrenceID}/permissions/respond';
};
export type RespondScheduledJobPermissionErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type RespondScheduledJobPermissionResponses = {
    /**
     * Success
     */
    202: unknown;
};
export type RespondScheduledJobQuestionData = {
    body: QuestionResponseRequest;
    path: {
        orgID: string;
        workspaceID: string;
        jobID: string;
        occurrenceID: string;
        questionID: string;
    };
    query?: never;
    url: '/api/organizations/{orgID}/workspaces/{workspaceID}/scheduled-jobs/{jobID}/runs/{occurrenceID}/questions/{questionID}/respond';
};
export type RespondScheduledJobQuestionErrors = {
    /**
     * Invalid input
     */
    400: unknown;
    /**
     * Forbidden
     */
    403: unknown;
    /**
     * Unavailable resource
     */
    404: unknown;
    /**
     * Revision or execution conflict
     */
    409: unknown;
};
export type RespondScheduledJobQuestionResponses = {
    /**
     * Success
     */
    200: {
        status: string;
    };
};
export type RespondScheduledJobQuestionResponse = RespondScheduledJobQuestionResponses[keyof RespondScheduledJobQuestionResponses];
