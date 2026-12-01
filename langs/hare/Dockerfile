FROM alpine:3.24 AS builder

RUN apk add --no-cache gcc make musl-dev qbe scdoc

ENV VER=0.26.3

WORKDIR /harec-$VER

ADD --unpack https://git.sr.ht/~sircmpwn/harec/archive/$VER.tar.gz /

RUN mv configs/linux.mk config.mk \
 && make install

WORKDIR /hare-$VER

ADD --unpack https://git.sr.ht/~sircmpwn/hare/archive/$VER.tar.gz /

RUN mv configs/linux.mk config.mk \
 && make && make install

RUN strip /usr/local/bin/hare \
          /usr/local/bin/harec

FROM codegolf/lang-base

COPY --from=0 /bin/sh                    /bin/
COPY --from=0 /lib/ld-musl-*.so.1        /lib/
COPY --from=0 /usr/bin/as                \
              /usr/bin/ld                \
              /usr/bin/qbe               /usr/bin/
COPY --from=0 /usr/lib/libbfd-2.45.1.so  \
              /usr/lib/libctf.so.0       \
              /usr/lib/libjansson.so.4   \
              /usr/lib/libsframe.so.2    \
              /usr/lib/libz.so.1         \
              /usr/lib/libzstd.so.1      /usr/lib/
COPY --from=0 /usr/local/bin/hare        \
              /usr/local/bin/harec       /usr/local/bin/
COPY --from=0 /usr/local/src/hare/stdlib /usr/local/src/hare/stdlib

ENTRYPOINT ["hare"]

CMD ["version"]
