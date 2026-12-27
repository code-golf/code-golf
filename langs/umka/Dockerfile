FROM alpine:3.25 AS builder

RUN apk add --no-cache gcc make musl-dev

ENV VER=2.0

WORKDIR /umka

ADD https://github.com/vtereshkov/umka-lang.git#v$VER .

RUN make -j`nproc` install PREFIX=/usr

FROM codegolf/lang-base

COPY --from=0 /lib/ld-musl-*.so.1 /lib/
COPY --from=0 /usr/bin/umka       /usr/bin/

ENTRYPOINT ["umka"]
