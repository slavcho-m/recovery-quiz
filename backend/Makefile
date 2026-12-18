# Used by `sam build` (Metadata BuildMethod: makefile in infra/template.yaml).
#
# Why a makefile instead of SAM's built-in Go build: the built-in builder
# expects the handler's main package at the root of CodeUri, but this API's
# main package is cmd/api, a subpackage of the module. SAM runs this target
# from the backend directory and passes ARTIFACTS_DIR, the folder that gets
# zipped into the Lambda.
#
# arm64 is cheaper and faster on Lambda; CGO off gives a static binary (the
# provided.al2023 runtime has no matching libc to rely on); -trimpath keeps
# build machine paths out of the binary; -s -w strip debug info (smaller zip,
# faster cold start). The file must be named bootstrap: that is what the
# custom runtime executes.
build-ApiFunction:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(ARTIFACTS_DIR)/bootstrap ./cmd/api

# The FHIR exporter: same flags and reasons as above, its main package is
# cmd/exporter.
build-ExporterFunction:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(ARTIFACTS_DIR)/bootstrap ./cmd/exporter
