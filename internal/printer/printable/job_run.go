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

package printable

import (
	"path"
	"strconv"

	openv1alpha1resource "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/resources"
	openv1alpha1service "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/services"
	"github.com/coscene-io/cocli/internal/printer/table"
	"google.golang.org/protobuf/proto"
)

type JobRuns []*openv1alpha1resource.JobRun

func (jobs JobRuns) ToProtoMessage() proto.Message {
	return &openv1alpha1service.ListJobRunsResponse{JobRuns: jobs, TotalSize: int64(len(jobs))}
}

func (jobs JobRuns) ToTable(_ *table.PrintOpts) table.Table {
	t := table.Table{ColumnDefs: []table.ColumnDefinition{
		{FieldName: "NUMBER", TrimSize: 10},
		{FieldName: "STATE", TrimSize: 12},
		{FieldName: "JOB RUN ID", TrimSize: 36},
		{FieldName: "RECORD ID", TrimSize: 36},
	}}
	for _, job := range jobs {
		record := job.GetRecord()
		if record != "" {
			record = path.Base(record)
		}
		t.Rows = append(t.Rows, []string{
			strconv.FormatInt(job.GetNumber(), 10), job.GetState().String(), path.Base(job.GetName()), record,
		})
	}
	return t
}
