FROM alpine:3.24 AS builder

RUN apk add --no-cache curl gcc libtool m4 make musl-dev xz

ENV VER=1.0.2

RUN curl -#L https://www.complang.tuwien.ac.at/forth/gforth/gforth-$VER.tar.xz \
  | tar xJ --strip-components 1

RUN ./configure      \
    --prefix=/usr    \
    --without-check  \
    --without-debug  \
    --without-minos2 \
 && make install     \
 && strip /usr/bin/gforth

FROM codegolf/lang-base

COPY --from=0 --parents /lib/ld-musl-*.so.1                                   \
                        /usr/lib/libltdl.so.7*                                \
                        /usr/lib/gforth/*/amd64/libcc-named/libgflibc.la      \
                        /usr/lib/gforth/*/amd64/libcc-named/libgflibc.so.0*   \
                        /usr/lib/gforth/*/amd64/libcc-named/libgfpthread.la   \
                        /usr/lib/gforth/*/amd64/libcc-named/libgfpthread.so.0* /

COPY --from=0 /usr/bin/gforth             /usr/bin/forth
COPY --from=0 /usr/lib/gforth/*/gforth.fi /usr/lib/gforth/site-forth/

ENTRYPOINT ["forth"]

CMD ["--version"]
