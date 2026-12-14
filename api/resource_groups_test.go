// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"reflect"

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

	It("keeps the legacy type and converter compatible with ResourceGroup", func() {
		response := &api.OpenAPIResourceGroup{Id: groupID, Name: "platform"}
		Expect(api.ConvertToTeam(response)).To(Equal(api.ConvertToResourceGroup(response)))
		Expect(reflect.TypeFor[api.Team]()).To(Equal(reflect.TypeFor[api.ResourceGroup]()))
		Expect(reflect.TypeFor[api.Team]().Name()).To(Equal("ResourceGroup"))
	})

	It("invites members through both SDK method names", func() {
		const email = "user@example.com"
		request := openapi.ApiResourceGroupsInviteMemberRequest{ApiService: groups}
		groups.EXPECT().ResourceGroupsInviteMember(mock.Anything, groupID).Return(request).Twice()
		groups.EXPECT().ResourceGroupsInviteMemberExecute(request.ResourceGroupsInviteMemberRequest(
			openapi.ResourceGroupsInviteMemberRequest{UserEmail: email, Role: 1},
		)).Return(nil, nil).Twice()

		Expect(client.AddResourceGroupMember(groupID, email, 1)).To(Succeed())
		Expect(client.AddTeamMember(groupID, email, 1)).To(Succeed())
	})

	It("removes members through both SDK method names", func() {
		const userID = 12
		request := openapi.ApiResourceGroupsRemoveMemberRequest{ApiService: groups}
		groups.EXPECT().ResourceGroupsRemoveMember(mock.Anything, groupID, userID).Return(request).Twice()
		groups.EXPECT().ResourceGroupsRemoveMemberExecute(request).Return(nil, nil).Twice()

		Expect(client.RemoveResourceGroupMember(groupID, userID)).To(Succeed())
		Expect(client.RemoveTeamMember(groupID, userID)).To(Succeed())
	})

	It("returns the same membership through both SDK method names", func() {
		request := openapi.ApiResourceGroupsListMembersRequest{ApiService: groups}
		groups.EXPECT().ResourceGroupsListMembers(mock.Anything, groupID).Return(request).Twice()
		groups.EXPECT().ResourceGroupsListMembersExecute(request).Return(
			[]openapi.ResourceGroupsListMembers200ResponseInner{{ResourceGroupId: groupID, UserId: 12, Role: 1}}, nil, nil,
		).Twice()

		expected := []api.TeamMember{{TeamId: groupID, UserId: 12, Role: 1}}
		Expect(client.ListResourceGroupMembers(groupID)).To(Equal(expected))
		Expect(client.ListTeamMembers(groupID)).To(Equal(expected))
	})
})
