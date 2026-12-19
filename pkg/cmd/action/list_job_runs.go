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
	"strings"

	openv1alpha1enums "buf.build/gen/go/coscene-io/coscene-openapi/protocolbuffers/go/coscene/openapi/dataplatform/v1alpha1/enums"
	"github.com/coscene-io/cocli/api"
	"github.com/coscene-io/cocli/internal/config"
	"github.com/coscene-io/cocli/internal/iostreams"
	"github.com/coscene-io/cocli/internal/printer"
	"github.com/coscene-io/cocli/internal/printer/printable"
	"github.com/coscene-io/cocli/pkg/cmd_utils"
	"github.com/spf13/cobra"
)

func NewListJobRunsCommand(cfgPath *string, io *iostreams.IOStreams, getProvider func(string) config.Provider) *cobra.Command {
	var projectSlug, state, output string
	var limit int
	cmd := &cobra.Command{
		Use:   "list-job-runs <action-run-name/id>",
		Short: "List job runs under an action run",
		Example: `  cocli action list-job-runs <uuid> -p my-project --limit 1000
  cocli action list-job-runs <uuid> -p my-project --state FAILED -o json`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			opts := api.ListJobRunsOptions{Limit: limit}
			if limit < 0 {
				exitf(io, "--limit must be non-negative")
			}
			if state != "" {
				v, ok := openv1alpha1enums.JobRunStateEnum_JobRunState_value[strings.ToUpper(state)]
				if !ok {
					exitf(io, "unknown job run state %q", state)
				}
				opts.State = openv1alpha1enums.JobRunStateEnum_JobRunState(v).Enum()
			}
			p, err := printer.Printer(output, &printer.Options{})
			if err != nil {
				exitf(io, "%v", err)
			}
			pm := cmd_utils.ProfileManager(cmd, getProvider, *cfgPath)
			proj, err := pm.ProjectName(cmd.Context(), projectSlug)
			if err != nil {
				exitf(io, "unable to get project name: %v", err)
			}
			actionRun, err := resolveActionRun(args[0], proj)
			if err != nil {
				exitf(io, "%v", err)
			}
			jobs, err := pm.JobRunCli().ListJobRuns(cmd.Context(), actionRun, opts)
			if err != nil {
				exitf(io, "%v", err)
			}
			if err := p.PrintObj(printable.JobRuns(jobs), io.Out); err != nil {
				exitf(io, "unable to print job runs: %v", err)
			}
		},
	}
	cmd.Flags().StringVarP(&projectSlug, "project", "p", "", "working project slug")
	cmd.Flags().StringVar(&state, "state", "", "filter locally by job state (e.g. FAILED)")
	cmd.Flags().IntVar(&limit, "limit", 0, "maximum matching job runs (0 = all)")
	cmd.Flags().StringVarP(&output, "output", "o", "table", "output format (table|json|yaml|csv)")
	return cmd
}
