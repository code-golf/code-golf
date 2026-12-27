FROM nimlang/nim:2.2.6-alpine-slim AS builder

ENV VER=0.11.1

WORKDIR /arturo

ADD https://github.com/arturo-lang/arturo.git#v$VER .

RUN ./build.nims --log --musl --pgo --release

FROM codegolf/lang-base

COPY --from=0 /arturo/bin/arturo /usr/bin/

ENTRYPOINT ["arturo"]

CMD ["--version"]
