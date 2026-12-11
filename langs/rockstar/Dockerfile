FROM mcr.microsoft.com/dotnet/sdk:10.0.405-alpine3.25-amd64 AS builder

RUN apk add --no-cache gcc musl-dev zlib-dev

ENV VER=2.0.52

WORKDIR /rockstar

ADD https://github.com/RockstarLang/rockstar.git#v$VER .

RUN dotnet publish Starship/Rockstar -c Release -o /out \
    -p:InvariantGlobalization=true -p:PublishAot=true -p:StaticExecutable=true

FROM codegolf/lang-base

COPY --from=0 /out/rockstar /usr/bin/

ENTRYPOINT ["rockstar"]

CMD ["--version"]
