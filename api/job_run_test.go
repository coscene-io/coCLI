// Copyright 2026 coScene
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package api

import (
	"context"
	"strconv"
	"strings"
	"testing"

	openv1alpha1enums "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/enums"
	openv1alpha1resource "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/resources"
	openv1alpha1service "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/services"
	"connectrpc.com/connect"
	"github.com/coscene-io/cocli/internal/name"
	"github.com/pkg/errors"
)

// stubJobRunServiceClient is a minimal connect client stub. ListJobRuns returns
// queued pages in order; the other methods return preset values.
type stubJobRunServiceClient struct {
	listPages [][]*openv1alpha1resource.JobRun
	listToken []string // next_page_token per page
	listCall  int
	totalSize int64

	getJobRun *openv1alpha1resource.JobRun
	dag       *openv1alpha1resource.JobRunDag
	logErr    error
}

func (s *stubJobRunServiceClient) ListJobRuns(_ context.Context, req *connect.Request[openv1alpha1service.ListJobRunsRequest]) (*connect.Response[openv1alpha1service.ListJobRunsResponse], error) {
	i := s.listCall
	if i >= len(s.listPages) || req.Msg.PageSize != 100 || (i == 0 && req.Msg.PageToken != "") || (i > 0 && req.Msg.PageToken != s.listToken[i-1]) {
		return nil, errors.New("unexpected page request")
	}
	s.listCall++
	return connect.NewResponse(&openv1alpha1service.ListJobRunsResponse{
		JobRuns:       s.listPages[i],
		NextPageToken: s.listToken[i],
		TotalSize:     s.totalSize,
	}), nil
}

func (s *stubJobRunServiceClient) GetJobRun(_ context.Context, _ *connect.Request[openv1alpha1service.GetJobRunRequest]) (*connect.Response[openv1alpha1resource.JobRun], error) {
	return connect.NewResponse(s.getJobRun), nil
}

func (s *stubJobRunServiceClient) GetJobRunDag(_ context.Context, _ *connect.Request[openv1alpha1service.GetJobRunDagRequest]) (*connect.Response[openv1alpha1resource.JobRunDag], error) {
	return connect.NewResponse(s.dag), nil
}

func (s *stubJobRunServiceClient) LogJobRun(_ context.Context, _ *connect.Request[openv1alpha1service.LogJobRunRequest]) (*connect.ServerStreamForClient[openv1alpha1service.LogJobRunResponse], error) {
	return nil, s.logErr
}

func TestJobRunClient_ListJobRunsPaginates(t *testing.T) {
	stub := &stubJobRunServiceClient{
		listPages: [][]*openv1alpha1resource.JobRun{
			{{Name: "jr1"}, {Name: "jr2"}},
			{{Name: "jr3"}},
		},
		listToken: []string{"tok", ""},
	}
	cli := NewJobRunClient(stub)

	runs, err := cli.ListJobRuns(context.Background(), &name.ActionRun{ProjectID: "p", ID: "ar"}, ListJobRunsOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(runs) != 3 {
		t.Fatalf("got %d runs across pages, want 3", len(runs))
	}
	if stub.listCall != 2 {
		t.Fatalf("expected 2 list calls (pagination), got %d", stub.listCall)
	}
}

func TestListJobRunsLimit(t *testing.T) {
	for _, limit := range []int{1, 100, 101, 1000} {
		stub := &stubJobRunServiceClient{totalSize: 2227}
		for page := 0; page < 10; page++ {
			var runs []*openv1alpha1resource.JobRun
			for i := 1; i <= 100; i++ {
				runs = append(runs, &openv1alpha1resource.JobRun{Number: int64(page*100 + i)})
			}
			stub.listPages = append(stub.listPages, runs)
			stub.listToken = append(stub.listToken, strconv.Itoa(page+1))
		}
		jobs, err := NewJobRunClient(stub).ListJobRuns(context.Background(), &name.ActionRun{}, ListJobRunsOptions{Limit: limit})
		if err != nil || len(jobs) != limit || jobs[limit-1].Number != int64(limit) || stub.listCall != (limit+99)/100 {
			t.Fatalf("limit %d: got %d jobs in %d calls, err %v", limit, len(jobs), stub.listCall, err)
		}
	}
}

func TestListJobRunsFiltersBeforeLimit(t *testing.T) {
	failed := openv1alpha1enums.JobRunStateEnum_FAILED
	stub := &stubJobRunServiceClient{
		listPages: [][]*openv1alpha1resource.JobRun{
			{{Number: 1, State: openv1alpha1enums.JobRunStateEnum_SUCCEEDED}},
			{{Number: 2, State: failed}, {Number: 3, State: failed}},
		},
		listToken: []string{"next", "more"},
	}
	jobs, err := NewJobRunClient(stub).ListJobRuns(context.Background(), &name.ActionRun{}, ListJobRunsOptions{Limit: 1, State: &failed})
	if err != nil || len(jobs) != 1 || jobs[0].Number != 2 {
		t.Fatalf("expected only job 2, got %v, err %v", jobs, err)
	}
}

func TestListJobRunsRejectsBrokenPagination(t *testing.T) {
	for _, tc := range []struct {
		tokens []string
		want   string
	}{
		{[]string{""}, "without a next page token"},
		{[]string{"next", "next"}, "repeated a page token"},
	} {
		stub := &stubJobRunServiceClient{
			listPages: [][]*openv1alpha1resource.JobRun{{{Number: 1}}, {{Number: 2}}},
			listToken: tc.tokens, totalSize: 3,
		}
		jobs, err := NewJobRunClient(stub).ListJobRuns(context.Background(), &name.ActionRun{}, ListJobRunsOptions{})
		if jobs != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("expected %q, got jobs %v, err %v", tc.want, jobs, err)
		}
	}
}

func TestJobRunClient_GetJobRun(t *testing.T) {
	cli := NewJobRunClient(&stubJobRunServiceClient{getJobRun: &openv1alpha1resource.JobRun{Name: "jr"}})
	got, err := cli.GetJobRun(context.Background(), "jr")
	if err != nil || got.GetName() != "jr" {
		t.Fatalf("got %v, err %v", got, err)
	}
}

func TestJobRunClient_GetJobRunDag(t *testing.T) {
	cli := NewJobRunClient(&stubJobRunServiceClient{dag: &openv1alpha1resource.JobRunDag{
		Nodes: map[string]*openv1alpha1resource.JobRunNode{"a": {Name: "a"}},
	}})
	got, err := cli.GetJobRunDag(context.Background(), "jr")
	if err != nil || len(got.GetNodes()) != 1 {
		t.Fatalf("got %v, err %v", got, err)
	}
}

func TestJobRunClient_LogJobRunError(t *testing.T) {
	cli := NewJobRunClient(&stubJobRunServiceClient{logErr: errors.New("dial failed")})
	if _, err := cli.LogJobRun(context.Background(), "jr", ""); err == nil {
		t.Fatal("expected error to be propagated")
	}
}
