ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "template-single"
DOCKER_NAME = "template-single"
API_PROTO_FILES=$(shell find api/* -name *.proto)

include ./hack/hack.mk

# make api
.PHONY: api
# generate api proto
api:
	protoc --proto_path=. \
		--proto_path=../bq-common/proto/third_party \
		--proto_path=./api \
		--bqcliv1.10_out="plugins=grpc,paths=source_relative:." \
		$(API_PROTO_FILES)

doc:
	protoc --proto_path=. \
		--proto_path=../bq-common/proto/third_party \
		--proto_path=./api \
		--doc_out=resource/docs \
		--openapi_out==paths=source_relative:resource/docs \
		$(API_PROTO_FILES)
