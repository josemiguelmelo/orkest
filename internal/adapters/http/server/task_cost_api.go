package httpapi

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	taskmodel "github.com/josemiguelmelo/orkest/internal/server/task/model"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
)

type taskCostReader interface {
	Summary(context.Context, costmodel.Scope) (costmodel.Summary, error)
	Overview(context.Context, costmodel.Scope) (costmodel.Summary, error)
	Visits(context.Context, costmodel.Scope, string, string, *int64, int) (costmodel.VisitPage, error)
	Runs(context.Context, costmodel.Scope, string, int) (costmodel.RunPage, error)
	Observations(context.Context, costmodel.Scope, string, string, int) (costmodel.ObservationPage, error)
}

type taskCostAccess interface {
	Get(context.Context, string, string, string, string) (taskmodel.Task, error)
}

type taskCostAPI struct {
	tasks   taskCostAccess
	service taskCostReader
}

func (a taskCostAPI) routes(r chi.Router) {
	const prefix = "/organizations/{orgID}/workspaces/{workspaceID}/tasks/{taskID}/costs"
	r.Get(prefix, a.summary)
	r.Get(prefix+"/runs", a.runs)
	r.Get(prefix+"/visits", a.visits)
	r.Get(prefix+"/runs/{runID}/observations", a.observations)
}

func (a taskCostAPI) authorize(w http.ResponseWriter, r *http.Request) (costmodel.Scope, bool) {
	orgID, workspaceID, taskID := scopeParams(r)
	scope := costmodel.Scope{OrganizationID: orgID, WorkspaceID: workspaceID, TaskID: taskID}
	if _, err := a.tasks.Get(r.Context(), currentUserID(r), orgID, workspaceID, taskID); err != nil {
		respondError(w, err)
		return scope, false
	}
	return scope, true
}

func (a taskCostAPI) summary(w http.ResponseWriter, r *http.Request) {
	scope, ok := a.authorize(w, r)
	if !ok {
		return
	}
	read := a.service.Summary
	if r.URL.Query().Get("includeVisits") == "false" {
		read = a.service.Overview
	}
	value, err := read(r.Context(), scope)
	respond(w, value, err, http.StatusOK)
}

func costPage(r *http.Request) (string, int, bool) {
	cursor := r.URL.Query().Get("after")
	if len(cursor) > 2048 {
		return "", 0, false
	}
	limit := 25
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 {
			return "", 0, false
		}
		limit = parsed
	}
	return cursor, limit, true
}

func (a taskCostAPI) runs(w http.ResponseWriter, r *http.Request) {
	scope, ok := a.authorize(w, r)
	if !ok {
		return
	}
	cursor, limit, ok := costPage(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	value, err := a.service.Runs(r.Context(), scope, cursor, limit)
	respond(w, value, err, http.StatusOK)
}

func (a taskCostAPI) visits(w http.ResponseWriter, r *http.Request) {
	scope, ok := a.authorize(w, r)
	if !ok {
		return
	}
	cursor, limit, ok := costPage(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	var after *int64
	if cursor != "" {
		version, err := strconv.ParseInt(cursor, 10, 64)
		if err != nil || version < 0 {
			writeError(w, http.StatusBadRequest, "invalid_request")
			return
		}
		after = &version
	}
	query := r.URL.Query()
	value, err := a.service.Visits(r.Context(), scope, query.Get("workflowId"), query.Get("stageId"), after, limit)
	respond(w, value, err, http.StatusOK)
}

func (a taskCostAPI) observations(w http.ResponseWriter, r *http.Request) {
	scope, ok := a.authorize(w, r)
	if !ok {
		return
	}
	cursor, limit, ok := costPage(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if cursor != "" {
		after, err := strconv.ParseInt(cursor, 10, 64)
		if err != nil || after < 0 {
			writeError(w, http.StatusBadRequest, "invalid_request")
			return
		}
	}
	value, err := a.service.Observations(r.Context(), scope, chi.URLParam(r, "runID"), cursor, limit)
	respond(w, value, err, http.StatusOK)
}
