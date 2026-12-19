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

package action

import (
	"bytes"
	"testing"

	openv1alpha1enums "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/enums"
	"github.com/coscene-io/cocli/internal/config"
	"github.com/coscene-io/cocli/internal/printer"
	"github.com/coscene-io/cocli/internal/printer/printable"
	"github.com/stretchr/testify/require"
)

func TestListJobRunsCommand(t *testing.T) {
	cfg := setupActionCmdTestConfigPath(t)
	root := NewRootCommand(&cfg, discardIO(), config.Provide)
	cmd, _, err := root.Find([]string{"list-job-runs"})
	require.NoError(t, err)
	require.Equal(t, "list-job-runs", cmd.Name())
	require.Error(t, cmd.Args(cmd, nil))
	require.NoError(t, cmd.Args(cmd, []string{"run"}))
	require.NoError(t, cmd.ParseFlags([]string{"-p", "project", "--limit", "1000", "--state", "FAILED", "-o", "json"}))
}

func TestJobRunOutput(t *testing.T) {
	jobs := printable.JobRuns{{
		Name: "projects/p/actionRuns/a/jobRuns/j", Number: 101,
		State: openv1alpha1enums.JobRunStateEnum_FAILED, Record: "projects/p/records/r",
	}}
	for _, format := range []string{"json", "table", "yaml", "csv"} {
		p, err := printer.Printer(format, &printer.Options{})
		require.NoError(t, err)
		var out bytes.Buffer
		require.NoError(t, p.PrintObj(jobs, &out))
		require.Contains(t, out.String(), "101")
		require.Contains(t, out.String(), "FAILED")
		if format == "json" {
			require.JSONEq(t, `{"jobRuns":[{"name":"projects/p/actionRuns/a/jobRuns/j","number":"101","state":"FAILED","record":"projects/p/records/r"}],"totalSize":"1"}`, out.String())
		}
	}
}
