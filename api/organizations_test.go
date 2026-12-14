// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/api/openapi_client"
)

var _ = Describe("Organizations", func() {
	var (
		clustersApiMock      *openapi_client.MockClustersAPI
		organizationsApiMock *openapi_client.MockOrganizationsAPI
		client               *api.Client
	)

	BeforeEach(func(ctx SpecContext) {
		clustersApiMock = openapi_client.NewMockClustersAPI(GinkgoT())
		organizationsApiMock = openapi_client.NewMockOrganizationsAPI(GinkgoT())
		apis := openapi_client.APIClient{
			ClustersAPI:      clustersApiMock,
			OrganizationsAPI: organizationsApiMock,
		}
		client = api.NewClientWithCustomDeps(ctx, api.Configuration{}, &apis, mockTime())
	})

	Context("ListOrganizations", func() {
		It("lists organizations", func() {
			expectedOrgs := []api.Organization{
				{Id: "org-1", Name: "fakeOrg1"},
				{Id: "org-2", Name: "fakeOrg2"},
			}

			organizationsApiMock.EXPECT().OrganizationsListOrganizations(mock.Anything).
				Return(openapi_client.ApiOrganizationsListOrganizationsRequest{ApiService: organizationsApiMock})
			organizationsApiMock.EXPECT().OrganizationsListOrganizationsExecute(mock.Anything).Return(expectedOrgs, nil, nil)
			orgs, err := client.ListOrganizations()

			Expect(err).NotTo(HaveOccurred())
			Expect(orgs).To(Equal(expectedOrgs))
		})

		It("handles HTTP 500 errors when the API fails", func() {
			apiErr := errors.New("internal server error")
			organizationsApiMock.EXPECT().OrganizationsListOrganizations(mock.Anything).
				Return(openapi_client.ApiOrganizationsListOrganizationsRequest{ApiService: organizationsApiMock})
			organizationsApiMock.EXPECT().OrganizationsListOrganizationsExecute(mock.Anything).
				Return(nil, &http.Response{StatusCode: 500}, apiErr)

			orgs, err := client.ListOrganizations()

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("internal server error"))
			Expect(orgs).To(BeNil())
		})

		It("handles HTTP 403 forbidden errors", func() {
			apiErr := errors.New("forbidden")
			organizationsApiMock.EXPECT().OrganizationsListOrganizations(mock.Anything).
				Return(openapi_client.ApiOrganizationsListOrganizationsRequest{ApiService: organizationsApiMock})
			organizationsApiMock.EXPECT().OrganizationsListOrganizationsExecute(mock.Anything).
				Return(nil, &http.Response{StatusCode: 403}, apiErr)

			orgs, err := client.ListOrganizations()

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("forbidden"))
			Expect(orgs).To(BeNil())
		})
	})

	Context("CreateOrganization", func() {
		It("creates an organization", func() {
			expectedOrg := api.Organization{
				Id:   "new-org-id",
				Name: "newOrg",
			}
			orgName := "newOrg"
			adminEmail := "admin@example.com"

			clustersApiMock.EXPECT().ClustersCreateOrganization(mock.Anything).
				Return(openapi_client.ApiClustersCreateOrganizationRequest{ApiService: clustersApiMock})
			clustersApiMock.EXPECT().ClustersCreateOrganizationExecute(mock.MatchedBy(func(r openapi_client.ApiClustersCreateOrganizationRequest) bool {
				val := reflect.ValueOf(r)
				payloadField := val.FieldByName("clustersCreateOrganizationRequest")
				if !payloadField.IsValid() || payloadField.IsNil() {
					return false
				}
				elem := payloadField.Elem()
				return elem.FieldByName("Name").String() == orgName &&
					elem.FieldByName("AdminEmail").String() == adminEmail
			})).Return(&expectedOrg, nil, nil)

			org, err := client.CreateOrganization(orgName, adminEmail)

			Expect(err).NotTo(HaveOccurred())
			Expect(org.Id).To(Equal(expectedOrg.Id))
			Expect(org.Name).To(Equal(expectedOrg.Name))
		})

		It("handles empty strings from API errors", func() {
			orgName := ""
			adminEmail := "admin@example.com"
			apiErr := errors.New("the api gave an error")

			clustersApiMock.EXPECT().ClustersCreateOrganization(mock.Anything).
				Return(openapi_client.ApiClustersCreateOrganizationRequest{ApiService: clustersApiMock})
			clustersApiMock.EXPECT().ClustersCreateOrganizationExecute(mock.MatchedBy(func(r openapi_client.ApiClustersCreateOrganizationRequest) bool {
				val := reflect.ValueOf(r)
				payloadField := val.FieldByName("clustersCreateOrganizationRequest")
				if !payloadField.IsValid() || payloadField.IsNil() {
					return false
				}
				elem := payloadField.Elem()
				return elem.FieldByName("Name").String() == orgName &&
					elem.FieldByName("AdminEmail").String() == adminEmail
			})).Return(nil, &http.Response{StatusCode: 400}, apiErr)

			org, err := client.CreateOrganization(orgName, adminEmail)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("the api gave an error"))
			Expect(org).To(BeNil())
		})

		It("handles invalid email formats from API errors", func() {
			orgName := "validOrg"
			adminEmail := "invalid-email"
			apiErr := errors.New("the api gave an error")

			clustersApiMock.EXPECT().ClustersCreateOrganization(mock.Anything).
				Return(openapi_client.ApiClustersCreateOrganizationRequest{ApiService: clustersApiMock})
			clustersApiMock.EXPECT().ClustersCreateOrganizationExecute(mock.MatchedBy(func(r openapi_client.ApiClustersCreateOrganizationRequest) bool {
				val := reflect.ValueOf(r)
				payloadField := val.FieldByName("clustersCreateOrganizationRequest")
				if !payloadField.IsValid() || payloadField.IsNil() {
					return false
				}
				elem := payloadField.Elem()
				return elem.FieldByName("Name").String() == orgName &&
					elem.FieldByName("AdminEmail").String() == adminEmail
			})).Return(nil, &http.Response{StatusCode: 400}, apiErr)

			org, err := client.CreateOrganization(orgName, adminEmail)

			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("the api gave an error"))
			Expect(org).To(BeNil())
		})

		It("handles context timeouts", func() {
			orgName := "timeoutOrg"
			adminEmail := "timeout@example.com"
			apiErr := context.DeadlineExceeded

			clustersApiMock.EXPECT().ClustersCreateOrganization(mock.Anything).
				Return(openapi_client.ApiClustersCreateOrganizationRequest{ApiService: clustersApiMock})
			clustersApiMock.EXPECT().ClustersCreateOrganizationExecute(mock.Anything).
				Return(nil, nil, apiErr)

			org, err := client.CreateOrganization(orgName, adminEmail)

			Expect(err).To(HaveOccurred())
			Expect(errors.Is(err, context.DeadlineExceeded)).To(BeTrue())
			Expect(org).To(BeNil())
		})
	})
})

var _ = Describe("Role mappings", func() {
	const orgId = "8316ee2f-87f8-424e-b925-7382dc50d662"
	var (
		organizationsApiMock *openapi_client.MockOrganizationsAPI
		client               *api.Client
		mapping              api.RoleMappingArgs
	)

	BeforeEach(func(ctx SpecContext) {
		organizationsApiMock = openapi_client.NewMockOrganizationsAPI(GinkgoT())
		apis := openapi_client.APIClient{OrganizationsAPI: organizationsApiMock}
		client = api.NewClientWithCustomDeps(ctx, api.Configuration{}, &apis, mockTime())
		mapping = api.RoleMappingArgs{ClaimKey: "groups", ClaimValue: "dev", ResourceType: "resource_group", ResourceId: "42", Relation: "member"}
	})

	It("lists role mappings of an organization", func() {
		expected := []api.RoleMapping{{ClaimKey: "groups", ClaimValue: "dev", ResourceType: "resource_group", ResourceId: "42", Relation: "member", OrganizationId: orgId}}
		organizationsApiMock.EXPECT().OrganizationsListRoleMappings(mock.Anything, orgId).
			Return(openapi_client.ApiOrganizationsListRoleMappingsRequest{ApiService: organizationsApiMock})
		organizationsApiMock.EXPECT().OrganizationsListRoleMappingsExecute(mock.Anything).Return(expected, nil, nil)

		mappings, err := client.ListRoleMappings(orgId)
		Expect(err).NotTo(HaveOccurred())
		Expect(mappings).To(Equal(expected))
	})

	It("sends the mapping when adding a role mapping", func() {
		organizationsApiMock.EXPECT().OrganizationsAddRoleMapping(mock.Anything, orgId).
			Return(openapi_client.ApiOrganizationsAddRoleMappingRequest{ApiService: organizationsApiMock})
		organizationsApiMock.EXPECT().OrganizationsAddRoleMappingExecute(mock.MatchedBy(func(r openapi_client.ApiOrganizationsAddRoleMappingRequest) bool {
			body, ok := requestBody[api.RoleMappingArgs](r, "organizationsAddRoleMappingRequest")
			return ok && body == mapping
		})).Return(nil, nil)

		Expect(client.AddRoleMapping(orgId, mapping)).To(Succeed())
	})

	It("sends the mapping when deleting a role mapping", func() {
		organizationsApiMock.EXPECT().OrganizationsDeleteRoleMapping(mock.Anything, orgId).
			Return(openapi_client.ApiOrganizationsDeleteRoleMappingRequest{ApiService: organizationsApiMock})
		organizationsApiMock.EXPECT().OrganizationsDeleteRoleMappingExecute(mock.MatchedBy(func(r openapi_client.ApiOrganizationsDeleteRoleMappingRequest) bool {
			body, ok := requestBody[api.RoleMappingArgs](r, "organizationsAddRoleMappingRequest")
			return ok && body == mapping
		})).Return(nil, nil)

		Expect(client.DeleteRoleMapping(orgId, mapping)).To(Succeed())
	})

	It("formats errors when deleting a role mapping fails", func() {
		organizationsApiMock.EXPECT().OrganizationsDeleteRoleMapping(mock.Anything, orgId).
			Return(openapi_client.ApiOrganizationsDeleteRoleMappingRequest{ApiService: organizationsApiMock})
		organizationsApiMock.EXPECT().OrganizationsDeleteRoleMappingExecute(mock.Anything).
			Return(&http.Response{StatusCode: 404}, errors.New("not found"))

		Expect(client.DeleteRoleMapping(orgId, mapping)).To(MatchError(ContainSubstring("not found")))
	})
})
