// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"fmt"

	cserrors "github.com/codesphere-cloud/cs-go/api/errors"
	"github.com/codesphere-cloud/cs-go/api/openapi_client"
)

// Fetches the team for a given team name.
// If the name is ambigous an error is thrown.
//
// Returns [NotFound] if no team with the given Id could be found
// Returns [Duplicated] if no team with the given Id could be found
func (client *Client) TeamIdByName(name string, orgId string) (Team, error) {
	teams, err := client.ListTeams(orgId)
	if err != nil {
		return Team{}, err
	}

	matchingTeams := []Team{}
	for _, t := range teams {
		if t.Name == name {
			matchingTeams = append(matchingTeams, t)
		}
	}

	if len(matchingTeams) == 0 {
		return Team{}, cserrors.NotFound(fmt.Sprintf("no team with name %s found", name))
	}

	if len(matchingTeams) > 1 {
		return Team{}, cserrors.Duplicated(fmt.Sprintf("multiple teams (%v) with the name %s found.", matchingTeams, name))
	}

	return matchingTeams[0], nil
}

// ListTeams lists resource groups. Use ListResourceGroups in new code.
func (c *Client) ListTeams(orgId string) ([]Team, error) {
	return c.ListResourceGroups(orgId)
}

// ListResourceGroups lists resource groups, optionally scoped to an organization.
func (c *Client) ListResourceGroups(orgId string) ([]ResourceGroup, error) {
	if orgId != "" {
		teams, r, err := c.api.OrganizationsAPI.OrganizationsListOrgResourceGroups(c.ctx, orgId).Execute()
		if err != nil {
			return nil, cserrors.FormatAPIError(r, err)
		}

		res := make([]Team, len(teams))
		for i, t := range teams {
			res[i] = *ConvertOrgTeamToTeam(t, orgId)
		}
		return res, nil
	}

	apiTeams, r, err := c.api.ResourceGroupsAPI.ResourceGroupsListResourceGroups(c.ctx).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	res := make([]Team, len(apiTeams))
	for i, t := range apiTeams {
		res[i] = *ConvertFromListTeams(t)
	}
	return res, nil
}

// GetTeam fetches a resource group. Use GetResourceGroup in new code.
func (c *Client) GetTeam(teamId int) (*Team, error) {
	return c.GetResourceGroup(teamId)
}

// GetResourceGroup fetches a resource group by ID.
func (c *Client) GetResourceGroup(resourceGroupId int) (*ResourceGroup, error) {
	team, r, err := c.api.ResourceGroupsAPI.ResourceGroupsGetResourceGroup(c.ctx, resourceGroupId).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	if team == nil {
		return nil, cserrors.NotFound("resource group not found")
	}
	return ConvertToTeam(team), nil
}

// CreateTeam creates a resource group. Use CreateResourceGroup in new code.
func (c *Client) CreateTeam(orgId string, name string, dc int) (*Team, error) {
	return c.CreateResourceGroup(orgId, name, dc)
}

// CreateResourceGroup creates a resource group, optionally in an organization.
func (c *Client) CreateResourceGroup(orgId string, name string, dc int) (*ResourceGroup, error) {
	body := openapi_client.ResourceGroupsCreateResourceGroupRequest{Name: name, Dc: dc}
	if orgId != "" {
		body.OrganizationId = &orgId
	}
	group, r, err := c.api.ResourceGroupsAPI.ResourceGroupsCreateResourceGroup(c.ctx).
		ResourceGroupsCreateResourceGroupRequest(body).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return ConvertToTeam(group), nil
}

// DeleteTeam deletes a resource group. Use DeleteResourceGroup in new code.
func (c *Client) DeleteTeam(teamId int) error {
	return c.DeleteResourceGroup(teamId)
}

// DeleteResourceGroup deletes a resource group by ID.
func (c *Client) DeleteResourceGroup(resourceGroupId int) error {
	r, err := c.api.ResourceGroupsAPI.ResourceGroupsDeleteResourceGroup(c.ctx, resourceGroupId).Execute()
	return cserrors.FormatAPIError(r, err)
}

func (c *Client) AddTeamMember(teamId int, email string, role int) error {
	r, err := c.api.ResourceGroupsAPI.ResourceGroupsInviteMember(c.ctx, teamId).
		ResourceGroupsInviteMemberRequest(openapi_client.ResourceGroupsInviteMemberRequest{
			UserEmail: email,
			Role:      role,
		}).Execute()
	if err != nil {
		return cserrors.FormatAPIError(r, err)
	}
	return nil
}

func (c *Client) RemoveTeamMember(teamId int, userId int) error {
	r, err := c.api.ResourceGroupsAPI.ResourceGroupsRemoveMember(c.ctx, teamId, userId).Execute()
	if err != nil {
		return cserrors.FormatAPIError(r, err)
	}
	return nil
}

func (c *Client) ListTeamMembers(teamId int) ([]TeamMember, error) {
	members, r, err := c.api.ResourceGroupsAPI.ResourceGroupsListMembers(c.ctx, teamId).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	res := make([]TeamMember, len(members))
	for i, m := range members {
		res[i] = ConvertToTeamMember(m)
	}
	return res, nil
}
