FROM debian:trixie-slim AS builder

RUN apt-get update                   \
 && DEBIAN_FRONTEND='noninteractive' \
    apt-get install --yes binutils

ENV VER=4.3.7

ADD --unpack https://github.com/HaxeFoundation/haxe/releases/download/$VER/haxe-$VER-linux64.tar.gz /

RUN strip /haxe_*/haxe /haxe_*/haxelib

FROM codegolf/lang-base

COPY --from=0 /lib/x86_64-linux-gnu/libc.so.6       \
              /lib/x86_64-linux-gnu/libdl.so.2      \
              /lib/x86_64-linux-gnu/libm.so.6       \
              /lib/x86_64-linux-gnu/libpthread.so.0 /lib/
COPY --from=0 /lib64/ld-linux-x86-64.so.2           /lib64/
COPY --from=0 /haxe_*/haxe                          \
              /haxe_*/haxelib                       /usr/bin/
COPY --from=0 /haxe_*/std                           /usr/share/haxe/std

ENTRYPOINT ["haxe"]

CMD ["--version"]
