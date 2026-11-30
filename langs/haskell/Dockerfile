FROM alpine:edge AS builder

ENV VER=9.14.1

RUN apk add --no-cache ghc=$VER-r2 musl-dev

RUN find /usr/lib -name '*.a' -delete

# Delete all libraries except 'ffi', 'ghc', 'gmp', and 'ncursesw'.
RUN find /usr/lib -not \(                    \
            -path '/usr/lib'                 \
        -or -path '/usr/lib/ghc-*'           \
        -or -path '/usr/lib/libffi.so*'      \
        -or -path '/usr/lib/libgmp.so*'      \
        -or -path '/usr/lib/libncursesw.so*' \
    \) -delete

# Delete unused binaries and libraries.
RUN rm -r /usr/lib/ghc-$VER/lib/x86_64-linux-ghc-$VER-*/Cabal-* \
          /usr/lib/ghc-$VER/lib/x86_64-linux-ghc-$VER-*/ghci-*  \
 && find /usr/lib/ghc-$VER/bin -type f                          \
    -not \( -name ghc-$VER -or -name runghc-$VER \) -delete

RUN ln -fs /usr/lib/ghc-$VER/bin/runghc-$VER /usr/bin/runghc

FROM codegolf/lang-base

COPY --from=0           /usr/bin/cc         /usr/bin/
COPY --from=0 --parents /lib/ld-musl-*.so.1 \
                        /usr/bin/runghc     \
                        /usr/lib            /

ENTRYPOINT ["runghc"]

CMD ["--version"]
