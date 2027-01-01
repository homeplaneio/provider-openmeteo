FROM gcr.io/distroless/static:nonroot

ARG TARGETOS
ARG TARGETARCH

ADD bin/${TARGETOS}_${TARGETARCH}/provider /usr/local/bin/provider-openmeteo

USER 65532
ENTRYPOINT ["provider-openmeteo"]
