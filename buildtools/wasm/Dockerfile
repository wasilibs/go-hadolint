FROM debian:13-slim AS build

RUN apt-get update && apt-get install -y build-essential curl git jq libffi-dev libgmp-dev libncurses-dev unzip xz-utils zlib1g-dev zstd

WORKDIR /ghc
RUN curl -fL --retry 5 https://github.com/haskell-wasm/ghc-wasm-meta/archive/5f0010a1fcad8bcbf6526be245d0aed0ff4b066e.tar.gz | tar xz --strip-components=1
RUN FLAVOUR=9.14 ./setup.sh

WORKDIR /workspace
COPY buildtools/wasm/version.txt version.txt
RUN curl -fL --retry 5 "https://github.com/hadolint/hadolint/archive/refs/tags/$(cat version.txt).tar.gz" | tar xz --strip-components=1

# Use GHC's matching Cabal and Cabal-syntax. GHC 9.14 ships containers 0.8
# and needs parallel 3.3. Cabal also solves ghc-experimental for the JS reactor.
RUN --mount=type=cache,target=/root/.ghc-wasm/.cabal/store \
  . ~/.ghc-wasm/env && wasm32-wasi-cabal build exe:hadolint \
  --constraint="Cabal installed" \
  --allow-newer=hadolint:containers,language-docker:containers,hadolint:parallel,hadolint:ghc-experimental
RUN . ~/.ghc-wasm/env && wasm-opt --enable-tail-call -Oz --converge -o hadolint.wasm \
  dist-newstyle/build/wasm32-wasi/ghc-*/hadolint-*/x/hadolint/build/hadolint/hadolint.wasm

FROM debian:13-slim
COPY --from=build /workspace/hadolint.wasm /hadolint.wasm
CMD ["cp", "hadolint.wasm", "/out/"]
