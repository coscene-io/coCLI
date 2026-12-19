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
	"fmt"

	openv1alpha1connect "buf.build/gen/go/coscene-io/coscene-openapi/connectrpc/go/coscene/openapi/dataplatform/v1alpha1/services/servicesconnect"
	openv1alpha1enums "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/enums"
	openv1alpha1resource "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/resources"
	openv1alpha1service "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/services"
	"connectrpc.com/connect"
	"github.com/coscene-io/cocli/internal/name"
)

// listJobRunsPageSize is the page size for ListJobRuns. The JobRunService proto
// constrains page_size to [10, 100].
const listJobRunsPageSize = 100

type ListJobRunsOptions struct {
	Limit int // Maximum matching jobs to return; zero means all.
	State *openv1alpha1enums.JobRunStateEnum_JobRunState
}

type JobRunInterface interface {
	ListJobRuns(ctx context.Context, actionRun *name.ActionRun, opts ListJobRunsOptions) ([]*openv1alpha1resource.JobRun, error)

	// GetJobRun gets a single job run by resource name.
	GetJobRun(ctx context.Context, jobRunName string) (*openv1alpha1resource.JobRun, error)

	// GetJobRunDag gets the DAG (nodes) of a job run.
	GetJobRunDag(ctx context.Context, jobRunName string) (*openv1alpha1resource.JobRunDag, error)

	// LogJobRun opens a server stream of log lines for a job run. node is
	// optional; when empty the server streams the default node.
	LogJobRun(ctx context.Context, jobRunName string, node string) (*connect.ServerStreamForClient[openv1alpha1service.LogJobRunResponse], error)
}

type jobRunClient struct {
	jobRunServiceClient openv1alpha1connect.JobRunServiceClient
}

func NewJobRunClient(jobRunServiceClient openv1alpha1connect.JobRunServiceClient) JobRunInterface {
	return &jobRunClient{jobRunServiceClient: jobRunServiceClient}
}

func (c *jobRunClient) ListJobRuns(ctx context.Context, actionRun *name.ActionRun, opts ListJobRunsOptions) ([]*openv1alpha1resource.JobRun, error) {
	var (
		pageToken string
		scanned   int64
		ret       []*openv1alpha1resource.JobRun
	)
	seen := make(map[string]bool)

	for {
		req := connect.NewRequest(&openv1alpha1service.ListJobRunsRequest{
			Parent:    actionRun.String(),
			PageSize:  listJobRunsPageSize,
			PageToken: pageToken,
		})
		res, err := c.jobRunServiceClient.ListJobRuns(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to list job runs: %w", err)
		}

		// OpenAPI has no state filter. Count matches, not scanned rows, toward the limit.
		for _, run := range res.Msg.GetJobRuns() {
			if opts.State != nil && run.GetState() != *opts.State {
				continue
			}
			ret = append(ret, run)
			if opts.Limit > 0 && len(ret) == opts.Limit {
				return ret, nil
			}
		}
		scanned += int64(len(res.Msg.GetJobRuns()))
		pageToken = res.Msg.GetNextPageToken()
		if pageToken == "" {
			if total := res.Msg.GetTotalSize(); total > scanned {
				return nil, fmt.Errorf("incomplete job run list: server returned %d of %d jobs without a next page token", scanned, total)
			}
			return ret, nil
		}
		if seen[pageToken] {
			return nil, fmt.Errorf("failed to list job runs: server repeated a page token")
		}
		seen[pageToken] = true
	}
}

func (c *jobRunClient) GetJobRun(ctx context.Context, jobRunName string) (*openv1alpha1resource.JobRun, error) {
	req := connect.NewRequest(&openv1alpha1service.GetJobRunRequest{Name: jobRunName})
	res, err := c.jobRunServiceClient.GetJobRun(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get job run: %w", err)
	}
	return res.Msg, nil
}

func (c *jobRunClient) GetJobRunDag(ctx context.Context, jobRunName string) (*openv1alpha1resource.JobRunDag, error) {
	req := connect.NewRequest(&openv1alpha1service.GetJobRunDagRequest{Name: jobRunName})
	res, err := c.jobRunServiceClient.GetJobRunDag(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get job run dag: %w", err)
	}
	return res.Msg, nil
}

func (c *jobRunClient) LogJobRun(ctx context.Context, jobRunName string, node string) (*connect.ServerStreamForClient[openv1alpha1service.LogJobRunResponse], error) {
	req := connect.NewRequest(&openv1alpha1service.LogJobRunRequest{
		Name: jobRunName,
		Node: node,
	})
	stream, err := c.jobRunServiceClient.LogJobRun(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to open job run log stream: %w", err)
	}
	return stream, nil
}
