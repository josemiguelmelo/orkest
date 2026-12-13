package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	problem "github.com/josemiguelmelo/orkest/internal/contracts/problem"
	taskmodel "github.com/josemiguelmelo/orkest/internal/server/task/model"
	costmodel "github.com/josemiguelmelo/orkest/internal/server/taskcost/model"
)

type costAccessFake struct {
	err   error
	scope []string
}

func (f *costAccessFake) Get(_ context.Context, user, org, workspace, task string) (taskmodel.Task, error) {
	f.scope = []string{user, org, workspace, task}
	return taskmodel.Task{}, f.err
}

type costReadFake struct {
	called      bool
	scope       costmodel.Scope
	cursor, run string
	limit       int
}

func (f *costReadFake) Summary(_ context.Context, s costmodel.Scope) (costmodel.Summary, error) {
	f.called = true
	f.scope = s
	return costmodel.Summary{Totals: []costmodel.Amount{{Amount: "0.000000001", Unit: "USD", Source: "reported"}}, Coverage: "partial"}, nil
}

func (f *costReadFake) Overview(ctx context.Context, s costmodel.Scope) (costmodel.Summary, error) {
	return f.Summary(ctx, s)
}

func (f *costReadFake) Visits(_ context.Context, s costmodel.Scope, _, _ string, _ *int64, l int) (costmodel.VisitPage, error) {
	f.called, f.scope, f.limit = true, s, l
	return costmodel.VisitPage{Visits: []costmodel.Visit{}}, nil
}

func (f *costReadFake) Runs(_ context.Context, s costmodel.Scope, c string, l int) (costmodel.RunPage, error) {
	f.called = true
	f.scope = s
	f.cursor = c
	f.limit = l
	return costmodel.RunPage{Runs: []costmodel.Run{}}, nil
}

func (f *costReadFake) Observations(_ context.Context, s costmodel.Scope, r, c string, l int) (costmodel.ObservationPage, error) {
	f.called = true
	f.scope = s
	f.run = r
	f.cursor = c
	f.limit = l
	return costmodel.ObservationPage{Observations: []costmodel.Observation{}}, nil
}

func TestTaskCostsAuthorizeEveryReadBeforeQuery(t *testing.T) {
	for _, suffix := range []string{"", "/visits", "/runs", "/runs/run/observations"} {
		t.Run(suffix, func(t *testing.T) {
			access := &costAccessFake{err: problem.ErrForbidden}
			reader := &costReadFake{}
			r := chi.NewRouter()
			taskCostAPI{tasks: access, service: reader}.routes(r)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/organizations/org/workspaces/foreign/tasks/task/costs"+suffix, nil))
			if w.Code != http.StatusForbidden || reader.called {
				t.Fatalf("authorization bypass: status=%d queried=%v", w.Code, reader.called)
			}
		})
	}
}

func TestTaskCostsReadOnlyScopedPaginationAndDecimals(t *testing.T) {
	for _, tc := range []struct {
		suffix string
		limit  int
		run    string
	}{{"", 0, ""}, {"/runs?after=cursor&limit=2", 2, ""}, {"/runs/run/observations?after=2&limit=2", 2, "run"}} {
		t.Run(tc.suffix, func(t *testing.T) {
			access := &costAccessFake{}
			reader := &costReadFake{}
			r := chi.NewRouter()
			taskCostAPI{tasks: access, service: reader}.routes(r)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/organizations/org/workspaces/ws/tasks/task/costs"+tc.suffix, nil))
			if w.Code != http.StatusOK || reader.scope != (costmodel.Scope{OrganizationID: "org", WorkspaceID: "ws", TaskID: "task"}) || reader.limit != tc.limit || reader.run != tc.run {
				t.Fatalf("wrong scope/page: %d %#v", w.Code, reader)
			}
			if tc.suffix == "" && !strings.Contains(w.Body.String(), `"amount":"0.000000001"`) {
				t.Fatalf("lost exact decimal: %s", w.Body.String())
			}
		})
	}
}

func TestTaskCostsRejectUnboundedPages(t *testing.T) {
	for _, query := range []string{"limit=0", "limit=101", "limit=bad", "after=" + strings.Repeat("a", 2049)} {
		access := &costAccessFake{}
		reader := &costReadFake{}
		r := chi.NewRouter()
		taskCostAPI{tasks: access, service: reader}.routes(r)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/organizations/org/workspaces/ws/tasks/task/costs/runs?"+query, nil))
		if w.Code != http.StatusBadRequest || reader.called {
			t.Fatalf("accepted unbounded query %q: %d", query, w.Code)
		}
	}
}

func TestTaskCostObservationsRejectInvalidCursors(t *testing.T) {
	for _, cursor := range []string{"-1", "bad", "999999999999999999999999999"} {
		access := &costAccessFake{}
		reader := &costReadFake{}
		r := chi.NewRouter()
		taskCostAPI{tasks: access, service: reader}.routes(r)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/organizations/org/workspaces/ws/tasks/task/costs/runs/run/observations?after="+cursor, nil))
		if w.Code != http.StatusBadRequest || reader.called {
			t.Fatalf("accepted invalid cursor %q: %d", cursor, w.Code)
		}
	}
}

func TestTaskCostsDoNotExposeMutationRoutes(t *testing.T) {
	reader := &costReadFake{}
	r := chi.NewRouter()
	taskCostAPI{tasks: &costAccessFake{}, service: reader}.routes(r)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, "/organizations/org/workspaces/ws/tasks/task/costs", nil))
		if w.Code != http.StatusMethodNotAllowed || reader.called {
			t.Fatalf("exposed cost mutation %s: %d", method, w.Code)
		}
	}
}
