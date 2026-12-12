// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api

import (
	cserrors "github.com/codesphere-cloud/cs-go/api/errors"
)

// ListManagedServices lists managed services of a resource group. The generated client still sends
// the legacy team query parameter, which the backend accepts as an alias for resourceGroup.
func (c *Client) ListManagedServices(resourceGroupId int, includeDeleted bool) ([]ManagedService, error) {
	req := c.api.ManagedServicesAPI.ManagedServicesList(c.ctx).Team(resourceGroupId).IncludeDeleted(includeDeleted)
	services, r, err := req.Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return services, nil
}

// GetManagedService returns the details of a single managed service.
func (c *Client) GetManagedService(id string) (map[string]interface{}, error) {
	details, r, err := c.api.ManagedServicesAPI.ManagedServicesGetDetails(c.ctx, id).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return details, nil
}

// ListManagedServiceProviders lists the available managed service providers.
func (c *Client) ListManagedServiceProviders() ([]ManagedServiceProvider, error) {
	providers, r, err := c.api.ManagedServicesAPI.ManagedServicesListProviders(c.ctx).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return providers, nil
}

// CreateManagedService creates a new managed service.
func (c *Client) CreateManagedService(args CreateManagedServiceRequest) (*ManagedService, error) {
	svc, r, err := c.api.ManagedServicesAPI.ManagedServicesCreate(c.ctx).ManagedServicesCreateRequest(args).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return svc, nil
}

// UpdateManagedService updates an existing managed service.
func (c *Client) UpdateManagedService(id string, args UpdateManagedServiceRequest) (*ManagedService, error) {
	svc, r, err := c.api.ManagedServicesAPI.ManagedServicesUpdate(c.ctx, id).ManagedServicesUpdateRequest(args).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return svc, nil
}

// DeleteManagedService deletes a managed service.
func (c *Client) DeleteManagedService(id string) error {
	r, err := c.api.ManagedServicesAPI.ManagedServicesDelete(c.ctx, id).Execute()
	if err != nil {
		return cserrors.FormatAPIError(r, err)
	}
	return nil
}

// ScheduleManagedServiceBackup schedules a backup for a managed service.
func (c *Client) ScheduleManagedServiceBackup(id string) (*ManagedServiceBackup, error) {
	backup, r, err := c.api.ManagedServicesAPI.ManagedServicesScheduleBackup(c.ctx, id).Execute()
	if err != nil {
		return nil, cserrors.FormatAPIError(r, err)
	}
	return backup, nil
}

// NewManagedServiceProviderRef builds the provider reference for a create request. The backend
// requires schemaVersion; the deprecated version alias is no longer accepted.
func NewManagedServiceProviderRef(name, schemaVersion string) ManagedServiceProviderRef {
	return ManagedServiceProviderRef{Name: name, SchemaVersion: &schemaVersion}
}
