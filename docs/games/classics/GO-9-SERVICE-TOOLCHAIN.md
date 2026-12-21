# BongGoggles social service toolchain

The GO-9 reachable vulnerability scan under Go 1.23.12 reported 40 standard-library vulnerabilities, with fixes extending through Go 1.26.12. The repository-level service build is pinned to Go 1.26.12 via `bash cmd/bong-goggles-social/build.sh`; this avoids changing the shared root module's Go baseline or triggering unrelated qualification.

For the separately gated production release, the existing Render service `bonggoggles-social` must use this build command (output remains `bg-social`) and keep its existing start command `./bg-social`. Its live build command currently uses plain `go build`; changing the running service or deploying is not part of GO-9 repository qualification. The release gate must verify the resulting binary's Go build version and vulnerability scan before activation.

The isolated GO-9 qualification uses the same pinned compiler for actual service build, focused test compilation, and reachable vulnerability scan. No security exception or scanner suppression is authorized.
