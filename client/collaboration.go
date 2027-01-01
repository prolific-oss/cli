package client

import (
	"fmt"
	"net/http"

	"github.com/prolific-oss/cli/model"
)

// GetWorkspaces will return a paginated list of workspaces.
func (c *Client) GetWorkspaces(limit, offset int) (*ListWorkspacesResponse, error) {
	var response ListWorkspacesResponse

	url := fmt.Sprintf("/api/v1/workspaces/?limit=%v&offset=%v", limit, offset)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetWorkspaceBalance will return the balance for a workspace.
func (c *Client) GetWorkspaceBalance(workspaceID string) (*WorkspaceBalanceResponse, error) {
	var response WorkspaceBalanceResponse

	url := fmt.Sprintf("/api/v1/workspaces/%s/balance/", workspaceID)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateWorkspace will create you a workspace
func (c *Client) CreateWorkspace(workspace model.Workspace) (*CreateWorkspacesResponse, error) {
	var response CreateWorkspacesResponse

	url := "/api/v1/workspaces/"
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(workspace).
		Status(http.StatusCreated).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateInvitation will create invitations for the given email addresses
func (c *Client) CreateInvitation(invitation model.CreateInvitation) (*CreateInvitationResponse, error) {
	var response CreateInvitationResponse

	url := "/api/v1/invitations/"
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(invitation).
		Status(http.StatusCreated).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetProjects will return the projects for the given workspace ID
func (c *Client) GetProjects(workspaceID string, limit, offset int) (*ListProjectsResponse, error) {
	var response ListProjectsResponse

	url := fmt.Sprintf("/api/v1/workspaces/%s/projects/?limit=%v&offset=%v", workspaceID, limit, offset)
	_, err := c.ExecuteBuilder().GetInto(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// GetProject will return the project for the given project ID
func (c *Client) GetProject(ID string) (*model.Project, error) {
	var response model.Project

	url := fmt.Sprintf("/api/v1/projects/%s/", ID)
	_, err := c.ExecuteBuilder().Get(url, &response)
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// CreateProject will create you a project
func (c *Client) CreateProject(workspaceID string, project model.Project) (*CreateProjectResponse, error) {
	var response CreateProjectResponse

	url := fmt.Sprintf("/api/v1/workspaces/%s/projects/", workspaceID)
	_, err := c.ExecuteBuilder().
		PostRequest(url).
		Body(project).
		Decode(&response).
		Execute()
	if err != nil {
		return nil, err
	}

	return &response, nil
}
