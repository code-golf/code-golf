FROM rust:1.100.1-alpine3.24 AS builder

RUN apk add --no-cache gcc git m4 make musl-dev patch

ENV VER=1b7edc9
ENV CARGO_NET_GIT_FETCH_WITH_CLI=true

WORKDIR /whitespace

ADD https://github.com/thaliaarchi/lazy-wspace.git?commit=$VER .

COPY eof.patch     .
COPY whitespace.rs lazy-wspace/src/bin/wspace.rs

RUN patch -p1 < eof.patch                                      \
 && cargo build --locked --release -p lazy-wspace --bin wspace \
 && strip target/release/wspace

FROM codegolf/lang-base

COPY --from=0 /whitespace/target/release/wspace /usr/bin/whitespace

ENTRYPOINT ["whitespace"]
