
OPENAPI_DIR = ./api/openapi_client

all: format build

format:
	go fmt ./...

lint: install-build-deps
	go tool golangci-lint run

test:
	# -count=1 to disable caching test results
	go test ./api/... ./cli/... ./pkg/... ./mcp-server/... -count=1

coverage:
	go test ./api/... ./cli/... ./pkg/... ./mcp-server/... -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out

coverage-html: coverage
	go tool cover -html=coverage.out

test-int: build
	go test ./int/... -count=1 -v

generate: install-build-deps
	go generate ./...

build:
	go build -C cli -o ../cs

GOBIN ?= $(shell go env GOPATH)/bin
install: build
	mv cs ${GOBIN}/

generate-client:
ifeq (, $(shell which openapi-generator))
	$(error "openapi-generator not found, please install, e.g. using brew. See https://openapi-generator.tech/docs/installation")
endif
	rm -rf ${OPENAPI_DIR}
	openapi-generator generate -g go -o ${OPENAPI_DIR} -i https://cloud.codesphere.com/api/docs \
	    --additional-properties=generateInterfaces=true,isGoSubmodule=true,withGoMod=false,packageName=openapi_client,disallowAdditionalPropertiesIfNotSet=false \
	    --openapi-normalizer SIMPLIFY_BOOLEAN_ENUM=false \
	    --type-mappings=integer=int \
	    --template-dir openapi-template \
	    --skip-validate-spec # TODO: remove once the Codesphere openapi spec is fixed
	# Remove all non-go files
	rm -r \
		${OPENAPI_DIR}/.gitignore \
		${OPENAPI_DIR}/.openapi-generator/FILES \
		${OPENAPI_DIR}/.openapi-generator-ignore \
		${OPENAPI_DIR}/.travis.yml \
		${OPENAPI_DIR}/api \
		${OPENAPI_DIR}/docs \
		${OPENAPI_DIR}/git_push.sh \
		${OPENAPI_DIR}/README.md \
		${OPENAPI_DIR}/test
	make generate

release-binaries: install-build-deps
	go tool goreleaser release --verbose --skip=validate --skip=publish --clean --snapshot
 
generate-api: generate-client format

.PHONY: docs
docs:
	rm -rf docs
	mkdir docs
	go run -ldflags="-X 'github.com/codesphere-cloud/cs-go/pkg/io.binName=cs'" hack/gendocs/main.go 
	cp docs/cs.md docs/README.md

DOCS_OUTPUT ?= docs-docusaurus
DOCS_VERSION ?= development
.PHONY: docs-docusaurus
docs-docusaurus:
	rm -rf "$(DOCS_OUTPUT)"
	go run -ldflags="-X 'github.com/codesphere-cloud/cs-go/pkg/io.binName=cs'" hack/gendocs/main.go --docusaurus --output "$(DOCS_OUTPUT)" --version "$(DOCS_VERSION)"

generate-license: generate
	go-licenses report --template .NOTICE.template  ./... > NOTICE
	copywrite headers apply

install-build-deps:
ifeq (, $(shell which go-licenses))
	go install github.com/google/go-licenses@v1.6.0
endif
ifeq (, $(shell which copywrite))
	go install github.com/hashicorp/copywrite@v0.22.0
endif
