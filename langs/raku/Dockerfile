FROM alpine:3.25 AS builder

RUN apk add --no-cache gcc git make musl-dev perl

ENV VER=2026.12

WORKDIR /raku

ADD https://github.com/rakudo/rakudo.git#$VER .

RUN ./Configure.pl            \
    --gen-moar                \
    --prefix=/usr             \
 && make -j`nproc` install    \
 && strip /usr/bin/rakudo     \
          /usr/lib/libmoar.so \
 && rm -r /usr/share/nqp/lib/profiler

FROM codegolf/lang-base

COPY --from=0           /usr/bin/rakudo     /usr/bin/raku
COPY --from=0 --parents /lib/ld-musl-*.so.1 \
                        /usr/lib/libmoar.so \
                        /usr/share/nqp      \
                        /usr/share/perl6    /

ENTRYPOINT ["raku"]

CMD ["--version"]
