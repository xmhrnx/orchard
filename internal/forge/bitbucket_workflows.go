package forge

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type bitbucketPipeline struct {
	UUID        string    `json:"uuid"`
	BuildNumber int       `json:"build_number"`
	CreatedOn   time.Time `json:"created_on"`
	CompletedOn time.Time `json:"completed_on"`
	State       struct {
		Name   string `json:"name"`
		Result *struct {
			Name string `json:"name"`
		} `json:"result"`
		Stage *struct {
			Name string `json:"name"`
		} `json:"stage"`
	} `json:"state"`
	Target struct {
		RefName string `json:"ref_name"`
		Commit  struct {
			Hash string `json:"hash"`
		} `json:"commit"`
	} `json:"target"`
	Trigger struct {
		Name string `json:"name"`
	} `json:"trigger"`
	Creator struct {
		DisplayName string `json:"display_name"`
	} `json:"creator"`
}

// errBitbucketUnsupported marks run actions Bitbucket's API lacks.
var errBitbucketUnsupported = errors.New("Bitbucket Pipelines can't do this through its API")

// bitbucketPipelineID stands for the repository's pipeline definition.
const bitbucketPipelineID = "pipeline"

func (c *bitbucketClient) WorkflowCaps() WorkflowCaps {
	return WorkflowCaps{Cancel: true, Dispatch: true}
}

func (c *bitbucketClient) WorkflowRuns(ctx context.Context, repo string) ([]WorkflowRun, error) {
	p, err := repoPath(repo)
	if err != nil {
		return nil, err
	}
	var page bitbucketPage[bitbucketPipeline]
	endpoint := c.base + "/repositories/" + p + "/pipelines/?sort=-created_on&pagelen=50"
	if _, err := c.http.get(ctx, endpoint, &page); err != nil {
		return nil, err
	}
	runs := make([]WorkflowRun, len(page.Values))
	for i, pl := range page.Values {
		runs[i] = WorkflowRun{
			ID: pl.UUID, Number: pl.BuildNumber, Workflow: "Pipeline",
			Title:  fmt.Sprintf("Pipeline #%d on %s", pl.BuildNumber, pl.Target.RefName),
			Branch: pl.Target.RefName, Commit: pl.Target.Commit.Hash, Event: pl.Trigger.Name, Actor: pl.Creator.DisplayName,
			State: bitbucketState(pl), WebURL: fmt.Sprintf("https://bitbucket.org/%s/pipelines/results/%d", p, pl.BuildNumber),
			Created: pl.CreatedOn, Updated: pl.CompletedOn,
		}
	}
	return runs, nil
}

func bitbucketState(p bitbucketPipeline) RunState {
	switch p.State.Name {
	case "PENDING":
		return RunQueued
	case "IN_PROGRESS":
		if p.State.Stage != nil && p.State.Stage.Name == "PAUSED" {
			return RunWaiting
		}
		return RunRunning
	}
	if p.State.Result == nil {
		return RunFailed
	}
	switch p.State.Result.Name {
	case "SUCCESSFUL":
		return RunSucceeded
	case "STOPPED":
		return RunCancelled
	}
	return RunFailed
}

func (c *bitbucketClient) WorkflowDefinitions(context.Context, string) ([]Workflow, error) {
	return []Workflow{{ID: bitbucketPipelineID, Name: "Pipeline", Path: "bitbucket-pipelines.yml"}}, nil
}

func (c *bitbucketClient) RerunWorkflow(context.Context, string, string) error {
	return errBitbucketUnsupported
}

func (c *bitbucketClient) CancelWorkflow(ctx context.Context, repo, id string) error {
	base, err := c.repoURL(repo)
	if err != nil {
		return err
	}
	_, err = c.http.do(ctx, http.MethodPost, base+"/pipelines/"+escapeID(id)+"/stopPipeline", nil, nil)
	return err
}

func (c *bitbucketClient) DeleteWorkflowRun(context.Context, string, string) error {
	return errBitbucketUnsupported
}

func (c *bitbucketClient) DispatchWorkflow(ctx context.Context, repo, _, ref string) error {
	base, err := c.repoURL(repo)
	if err != nil {
		return err
	}
	body := map[string]any{"target": map[string]string{"type": "pipeline_ref_target", "ref_type": "branch", "ref_name": ref}}
	_, err = c.http.do(ctx, http.MethodPost, base+"/pipelines/", body, nil)
	return err
}
