// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api

import (
	"time"

	openapi "github.com/codesphere-cloud/cs-go/api/openapi_client"
)

type OpenAPIResourceGroup = openapi.ResourceGroupsGetResourceGroup200Response
type OpenAPITeam = OpenAPIResourceGroup
type OpenAPIListTeam = openapi.ResourceGroupsListResourceGroups200ResponseInner
type OpenAPIOrgTeam = openapi.OrganizationsListOrgResourceGroups200ResponseInner
type OpenAPITeamMember = openapi.ResourceGroupsListMembers200ResponseInner

type DataCenter = openapi.MetadataGetDatacenters200ResponseInner

// Team is the legacy name for a resource group.
type Team = ResourceGroup

// ResourceGroup is a Codesphere resource group.
type ResourceGroup struct {
	Id                  int     `json:"id"`
	DefaultDataCenterId int     `json:"defaultDataCenterId"`
	Name                string  `json:"name"`
	Description         *string `json:"description,omitempty"`
	AvatarId            *string `json:"avatarId,omitempty"`
	AvatarUrl           *string `json:"avatarUrl,omitempty"`
	IsFirst             *bool   `json:"isFirst,omitempty"`
	OrganizationId      *string `json:"organizationId,omitempty"`
	Role                *int    `json:"role,omitempty"`
}
type Domain = openapi.DomainsGetDomain200Response
type DomainVerificationStatus = openapi.DomainsGetDomain200ResponseDomainVerificationStatus
type UpdateDomainArgs = openapi.DomainsUpdateDomainRequest
type PathToWorkspaces = map[string][]*Workspace
type OrganizationMember = openapi.OrganizationsListOrgMembers200ResponseInner
type Organization = openapi.ClustersListAllOrganizations200ResponseInner
type SSHPublicKey = openapi.SshListPublicKeys200ResponseInner
type Workspace = openapi.WorkspacesGetWorkspace200Response
type Baseimage = openapi.MetadataGetWorkspaceBaseImages200ResponseInner
type WorkspaceStatus = openapi.WorkspacesGetWorkspaceStatus200Response
type CreateWorkspaceArgs = openapi.WorkspacesCreateWorkspaceRequest
type WorkspacePlan = openapi.MetadataGetWorkspacePlans200ResponseInner

type PipelineStatus = openapi.WorkspacesPipelineStatus200ResponseInner

// PreviewCommentThread is a comment thread on the deployed frontend (preview) of a workspace.
type PreviewCommentThread = openapi.WorkspacesListFrontendComments200ResponseInner

type TeamMember struct {
	UserId    int        `json:"userId"`
	TeamId    int        `json:"teamId"`
	Role      int        `json:"role"`
	Pending   bool       `json:"pending"`
	CreatedAt time.Time  `json:"createdAt"`
	Name      *string    `json:"name,omitempty"`
	Email     *string    `json:"email,omitempty"`
	AvatarUrl *string    `json:"avatarUrl,omitempty"`
	DeletedAt *time.Time `json:"deletedAt,omitempty"`
}

// ConvertToTeam converts a resource group response using the legacy SDK name.
//
// Deprecated: Use [ConvertToResourceGroup].
func ConvertToTeam(t *OpenAPITeam) *Team {
	return ConvertToResourceGroup(t)
}

func ConvertToResourceGroup(t *OpenAPIResourceGroup) *ResourceGroup {
	return &ResourceGroup{
		Id:                  t.Id,
		DefaultDataCenterId: t.DefaultDataCenterId,
		Name:                t.Name,
		Description:         nullableStringToPtr(t.Description),
		AvatarId:            nullableStringToPtr(t.AvatarId),
		AvatarUrl:           nullableStringToPtr(t.AvatarUrl),
		IsFirst:             t.IsFirst,
		OrganizationId:      t.OrganizationId,
		Role:                nil, // The get endpoint does not return a role.
	}
}

func ConvertOrgTeamToTeam(t OpenAPIOrgTeam, orgId string) *Team {
	return &Team{
		Id:                  t.Id,
		DefaultDataCenterId: t.DefaultDataCenterId,
		Name:                t.Name,
		Description:         t.Description,
		AvatarId:            t.AvatarId,
		AvatarUrl:           t.AvatarUrl,
		IsFirst:             t.IsFirst,
		OrganizationId:      &orgId,
		Role:                nil, // Org teams API does not return role
	}
}

func ConvertFromListTeams(t OpenAPIListTeam) *Team {
	role := t.Role
	return &Team{
		Id:                  t.Id,
		DefaultDataCenterId: t.DefaultDataCenterId,
		Name:                t.Name,
		Description:         nullableStringToPtr(t.Description),
		AvatarId:            nullableStringToPtr(t.AvatarId),
		AvatarUrl:           nullableStringToPtr(t.AvatarUrl),
		IsFirst:             t.IsFirst,
		OrganizationId:      t.OrganizationId,
		Role:                &role,
	}
}

func nullableStringToPtr(ns openapi.NullableString) *string {
	if ns.IsSet() && ns.Get() != nil {
		v := *ns.Get()
		return &v
	}
	return nil
}

func ConvertToTeamMember(t OpenAPITeamMember) TeamMember {
	return TeamMember{
		UserId:    t.UserId,
		TeamId:    t.ResourceGroupId,
		Role:      t.Role,
		Pending:   t.Pending,
		CreatedAt: t.CreatedAt,
		Name:      nullableStringToPtr(t.Name),
		Email:     nullableStringToPtr(t.Email),
		AvatarUrl: nullableStringToPtr(t.AvatarUrl),
		DeletedAt: t.DeletedAt,
	}
}

type Time interface {
	Sleep(time.Duration)
	Now() time.Time
}

type RealTime struct{}

func (r *RealTime) Now() time.Time {
	return time.Now()
}

func (r *RealTime) Sleep(t time.Duration) {
	time.Sleep(t)
}

type ManagedService = openapi.ManagedServicesList200ResponseInner
type ManagedServiceProvider = openapi.ManagedServicesListProviders200ResponseInner
type ManagedServiceBackup = openapi.ManagedServicesList200ResponseInnerBackupsOneOfEntriesInner
type ManagedServicePlan = openapi.ManagedServicesList200ResponseInnerPlan
type CreateManagedServiceRequest = openapi.ManagedServicesCreateRequest
type ManagedServiceProviderRef = openapi.ManagedServicesList200ResponseInnerProvider
type UpdateManagedServiceRequest = openapi.ManagedServicesUpdateRequest
