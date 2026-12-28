// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"errors"
	"net/http"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"

	"github.com/codesphere-cloud/cs-go/api"
	"github.com/codesphere-cloud/cs-go/api/openapi_client"
)

var _ = Describe("Clusters", func() {
	const orgId = "8316ee2f-87f8-424e-b925-7382dc50d662"
	var (
		clustersApiMock *openapi_client.MockClustersAPI
		client          *api.Client
	)

	BeforeEach(func(ctx SpecContext) {
		clustersApiMock = openapi_client.NewMockClustersAPI(GinkgoT())
		apis := openapi_client.APIClient{ClustersAPI: clustersApiMock}
		client = api.NewClientWithCustomDeps(ctx, api.Configuration{}, &apis, mockTime())
	})

	It("lists all organizations", func() {
		expected := []api.Organization{{Id: orgId, Name: "acme"}}
		clustersApiMock.EXPECT().ClustersListAllOrganizations(mock.Anything).
			Return(openapi_client.ApiClustersListAllOrganizationsRequest{ApiService: clustersApiMock})
		clustersApiMock.EXPECT().ClustersListAllOrganizationsExecute(mock.Anything).Return(expected, nil, nil)

		orgs, err := client.ListAllOrganizations()
		Expect(err).NotTo(HaveOccurred())
		Expect(orgs).To(Equal(expected))
	})

	It("formats errors when listing all organizations fails", func() {
		clustersApiMock.EXPECT().ClustersListAllOrganizations(mock.Anything).
			Return(openapi_client.ApiClustersListAllOrganizationsRequest{ApiService: clustersApiMock})
		clustersApiMock.EXPECT().ClustersListAllOrganizationsExecute(mock.Anything).
			Return(nil, &http.Response{StatusCode: 403}, errors.New("forbidden"))

		orgs, err := client.ListAllOrganizations()
		Expect(err).To(MatchError(ContainSubstring("forbidden")))
		Expect(orgs).To(BeNil())
	})

	It("deletes an organization", func() {
		clustersApiMock.EXPECT().ClustersDeleteOrganization(mock.Anything, orgId).
			Return(openapi_client.ApiClustersDeleteOrganizationRequest{ApiService: clustersApiMock})
		clustersApiMock.EXPECT().ClustersDeleteOrganizationExecute(mock.Anything).Return(nil, nil)

		Expect(client.DeleteOrganization(orgId)).To(Succeed())
	})

	It("sends the email when adding a cluster admin", func() {
		clustersApiMock.EXPECT().ClustersAddClusterAdmin(mock.Anything).
			Return(openapi_client.ApiClustersAddClusterAdminRequest{ApiService: clustersApiMock})
		clustersApiMock.EXPECT().ClustersAddClusterAdminExecute(mock.MatchedBy(func(r openapi_client.ApiClustersAddClusterAdminRequest) bool {
			body, ok := requestBody[openapi_client.ClustersAddClusterAdminRequest](r, "clustersAddClusterAdminRequest")
			return ok && body.Email == "admin@example.com"
		})).Return(nil, nil)

		Expect(client.AddClusterAdmin("admin@example.com")).To(Succeed())
	})
})
