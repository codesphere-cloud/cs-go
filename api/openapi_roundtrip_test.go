// Copyright (c) Codesphere Inc.
// SPDX-License-Identifier: Apache-2.0

package api_test

import (
	"encoding/json"
	"fmt"
	"strings"

	openapi "github.com/codesphere-cloud/cs-go/v2/api/openapi_client"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Generated OpenAPI model decoding", func() {
	It("round-trips an enabled backup with its schedule and configuration", func() {
		const payload = `{"enabled":true,"deleteRetentionDays":7,"intervalH":24,"config":{"bucket":"backups"},"secrets":{"key":"reference"}}`
		var backup openapi.ManagedServicesCreateRequestBackups
		Expect(json.Unmarshal([]byte(payload), &backup)).To(Succeed())
		Expect(backup.ManagedServicesCreateRequestBackupsOneOf).NotTo(BeNil())
		Expect(json.Marshal(backup)).To(MatchJSON(payload))
	})

	It("round-trips a disabled backup", func() {
		const payload = `{"enabled":false}`
		var backup openapi.ManagedServicesCreateRequestBackups
		Expect(json.Unmarshal([]byte(payload), &backup)).To(Succeed())
		Expect(backup.ManagedServicesCreateRequestBackupsOneOf1).NotTo(BeNil())
		Expect(json.Marshal(backup)).To(MatchJSON(payload))
	})

	It("rejects an enabled backup missing its required configuration", func() {
		var backup openapi.ManagedServicesCreateRequestBackups
		Expect(json.Unmarshal([]byte(`{"enabled":true}`), &backup)).To(HaveOccurred())
	})

	It("round-trips the result and artifact digests of a successful conversion", func() {
		digest := "sha256:" + strings.Repeat("a", 64)
		payload := fmt.Sprintf(`{"event":"data","data":{
			"kind":"converted","index":{"repository":"example.test/app","tag":"latest"},
			"images":{"web":%[1]q},"ciYamlDigest":%[1]q,"indexDigest":%[1]q,"warnings":[]
		}}`, digest)
		var event openapi.StaticBuildsEvents200Response
		Expect(json.Unmarshal([]byte(payload), &event)).To(Succeed())
		Expect(event.StaticBuildsEventsGetResponse).NotTo(BeNil())
		Expect(event.StaticBuildsEventsGetResponse.Data.StaticBuildsEventsGetResponseDataOneOf2).NotTo(BeNil())
		Expect(json.Marshal(event)).To(MatchJSON(payload))
	})

	It("round-trips a team-scoped provider request with its team IDs", func() {
		const payload = `{"gitUrl":"https://example.test/provider.git","scope":{"type":"team","teamIds":[42]}}`
		var request openapi.ManagedServicesUpsertProviderRequest
		Expect(json.Unmarshal([]byte(payload), &request)).To(Succeed())
		provider := request.ManagedServicesUpsertProviderRequestAnyOf2
		Expect(provider).NotTo(BeNil())
		Expect(provider.Scope).NotTo(BeNil())
		Expect(provider.Scope.ManagedServicesUpsertProviderRequestAnyOfScopeOneOf1).NotTo(BeNil())
		Expect(json.Marshal(request)).To(MatchJSON(payload))
	})

	It("rejects an unknown provider scope even when it has team IDs", func() {
		var scope openapi.ManagedServicesUpsertProviderRequestAnyOfScope
		Expect(json.Unmarshal([]byte(`{"type":"unknown","teamIds":[42]}`), &scope)).To(HaveOccurred())
	})

	It("decodes a list of supported backup store types", func() {
		const payload = `{"storeTypes":["s3"]}`
		var backups openapi.ManagedServicesListProviders200ResponseInnerAnyOfBackups
		Expect(json.Unmarshal([]byte(payload), &backups)).To(Succeed())
		Expect(backups.StoreTypes).To(Equal([]string{"s3"}))
	})
})
