// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"fmt"

	cserrors "github.com/codesphere-cloud/cs-go/v2/api/errors"
	"github.com/codesphere-cloud/cs-go/v2/api/openapi_client"
)

// Fetches the team for a given team name.
// If the name is ambigous an error is thrown.
//
// Returns [NotFound] if no team with the given Id could be found
// Returns [Duplicated] if no team with the given Id could be found
func (client *Client) TeamIdByName(name string, orgId string) (Team, error) {
	teams, err := client.ListResourceGroups(orgId)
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

// ListTeams lists resource groups.
//
// Deprecated: Use [Client.ListResourceGroups].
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

		res := make([]ResourceGroup, len(teams))
		for i, t := range teams {
			res[i] = *ConvertOrgTeamToTeam(t, orgId)
		}
		return res, nil
	}

	apiTeams, r, err := c.api.ResourceGroupsAPI.ResourceGroupsListResourceGroups(c.ctx).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	res := make([]ResourceGroup, len(apiTeams))
	for i, t := range apiTeams {
		res[i] = *ConvertFromListTeams(t)
	}
	return res, nil
}

// GetTeam fetches a resource group.
//
// Deprecated: Use [Client.GetResourceGroup].
func (c *Client) GetTeam(teamId int) (*Team, error) {
	return c.GetResourceGroup(teamId)
}

// GetResourceGroup fetches a resource group by ID.
func (c *Client) GetResourceGroup(resourceGroupId int) (*ResourceGroup, error) {
	group, r, err := c.api.ResourceGroupsAPI.ResourceGroupsGetResourceGroup(c.ctx, resourceGroupId).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	if group == nil {
		return nil, cserrors.NotFound("resource group not found")
	}
	return ConvertToResourceGroup(group), nil
}

// CreateTeam creates a resource group.
//
// Deprecated: Use [Client.CreateResourceGroup].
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
	return ConvertToResourceGroup(group), nil
}

// DeleteTeam deletes a resource group.
//
// Deprecated: Use [Client.DeleteResourceGroup].
func (c *Client) DeleteTeam(teamId int) error {
	return c.DeleteResourceGroup(teamId)
}

// DeleteResourceGroup deletes a resource group by ID.
func (c *Client) DeleteResourceGroup(resourceGroupId int) error {
	r, err := c.api.ResourceGroupsAPI.ResourceGroupsDeleteResourceGroup(c.ctx, resourceGroupId).Execute()
	return cserrors.FormatAPIError(r, err)
}

// AddTeamMember invites a member to a resource group.
//
// Deprecated: Use [Client.AddResourceGroupMember].
func (c *Client) AddTeamMember(teamId int, email string, role int) error {
	return c.AddResourceGroupMember(teamId, email, role)
}

// AddResourceGroupMember invites a member to a resource group.
func (c *Client) AddResourceGroupMember(resourceGroupId int, email string, role int) error {
	r, err := c.api.ResourceGroupsAPI.ResourceGroupsInviteMember(c.ctx, resourceGroupId).
		ResourceGroupsInviteMemberRequest(openapi_client.ResourceGroupsInviteMemberRequest{
			UserEmail: email,
			Role:      role,
		}).Execute()
	if err != nil {
		return cserrors.FormatAPIError(r, err)
	}
	return nil
}

// RemoveTeamMember removes a member from a resource group.
//
// Deprecated: Use [Client.RemoveResourceGroupMember].
func (c *Client) RemoveTeamMember(teamId int, userId int) error {
	return c.RemoveResourceGroupMember(teamId, userId)
}

// RemoveResourceGroupMember removes a member from a resource group.
func (c *Client) RemoveResourceGroupMember(resourceGroupId int, userId int) error {
	r, err := c.api.ResourceGroupsAPI.ResourceGroupsRemoveMember(c.ctx, resourceGroupId, userId).Execute()
	if err != nil {
		return cserrors.FormatAPIError(r, err)
	}
	return nil
}

// ListTeamMembers lists the members of a resource group.
//
// Deprecated: Use [Client.ListResourceGroupMembers].
func (c *Client) ListTeamMembers(teamId int) ([]TeamMember, error) {
	return c.ListResourceGroupMembers(teamId)
}

// ListResourceGroupMembers lists the members of a resource group.
func (c *Client) ListResourceGroupMembers(resourceGroupId int) ([]TeamMember, error) {
	members, r, err := c.api.ResourceGroupsAPI.ResourceGroupsListMembers(c.ctx, resourceGroupId).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	res := make([]TeamMember, len(members))
	for i, m := range members {
		res[i] = ConvertToTeamMember(m)
	}
	return res, nil
}
