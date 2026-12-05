// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"github.com/codesphere-cloud/cs-go/api"
	openapi "github.com/codesphere-cloud/cs-go/api/openapi_client"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"
)

var _ = Describe("Resource group API", func() {
	const groupID = 42

	var client *api.Client
	var groups *openapi.MockResourceGroupsAPI

	BeforeEach(func(ctx SpecContext) {
		groups = openapi.NewMockResourceGroupsAPI(GinkgoT())
		client = api.NewClientWithCustomDeps(ctx, api.Configuration{}, &openapi.APIClient{ResourceGroupsAPI: groups}, mockTime())
	})

	It("gets a resource group through the generated resource group service", func() {
		groups.EXPECT().ResourceGroupsGetResourceGroup(mock.Anything, groupID).
			Return(openapi.ApiResourceGroupsGetResourceGroupRequest{ApiService: groups}).Once()
		groups.EXPECT().ResourceGroupsGetResourceGroupExecute(mock.Anything).
			Return(&openapi.ResourceGroupsGetResourceGroup200Response{Id: groupID, Name: "platform"}, nil, nil).Once()

		group, err := client.GetResourceGroup(groupID)
		Expect(err).NotTo(HaveOccurred())
		Expect(group).To(Equal(&api.ResourceGroup{Id: groupID, Name: "platform"}))
	})

	It("uses the resource group service for callers of the legacy create method", func() {
		groups.EXPECT().ResourceGroupsCreateResourceGroup(mock.Anything).
			Return(openapi.ApiResourceGroupsCreateResourceGroupRequest{ApiService: groups}).Once()
		groups.EXPECT().ResourceGroupsCreateResourceGroupExecute(mock.Anything).
			Return(&openapi.ResourceGroupsGetResourceGroup200Response{Id: groupID, Name: "platform"}, nil, nil).Once()

		group, err := client.CreateTeam("", "platform", 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(group.Id).To(Equal(groupID))
	})
})
