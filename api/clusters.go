// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api

import (
	cserrors "github.com/codesphere-cloud/cs-go/api/errors"
	openapi "github.com/codesphere-cloud/cs-go/api/openapi_client"
)

// Requires cluster admin permissions.
func (c *Client) ListAllOrganizations() ([]Organization, error) {
	orgs, r, err := c.api.ClustersAPI.ClustersListAllOrganizations(c.ctx).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return orgs, nil
}

func (c *Client) DeleteOrganization(orgId string) error {
	r, err := c.api.ClustersAPI.ClustersDeleteOrganization(c.ctx, orgId).Execute()
	return cserrors.FormatAPIError(r, err)
}

func (c *Client) AddClusterAdmin(email string) error {
	req := openapi.NewClustersAddClusterAdminRequest(email)
	r, err := c.api.ClustersAPI.ClustersAddClusterAdmin(c.ctx).ClustersAddClusterAdminRequest(*req).Execute()
	return cserrors.FormatAPIError(r, err)
}

func (c *Client) ListIdpMappings() ([]IdpMapping, error) {
	mappings, r, err := c.api.ClustersAPI.ClustersListOrgMappings(c.ctx).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return mappings, nil
}

func (c *Client) AddIdpMapping(claimKey, claimValue, orgId string) error {
	req := openapi.NewClustersAddOrgMappingRequest(claimKey, claimValue, orgId)
	r, err := c.api.ClustersAPI.ClustersAddOrgMapping(c.ctx).ClustersAddOrgMappingRequest(*req).Execute()
	return cserrors.FormatAPIError(r, err)
}

func (c *Client) DeleteIdpMapping(claimKey, claimValue string) error {
	req := openapi.NewClustersDeleteOrgMappingRequest(claimKey, claimValue)
	r, err := c.api.ClustersAPI.ClustersDeleteOrgMapping(c.ctx).ClustersDeleteOrgMappingRequest(*req).Execute()
	return cserrors.FormatAPIError(r, err)
}
