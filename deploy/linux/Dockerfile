FROM golang:1.25-bookworm AS dev
WORKDIR /work/src
COPY src/go.mod src/go.sum ./
RUN go mod download
ENV CGO_ENABLED=0
COPY src/ ./
COPY config.json /work/
COPY deploy/linux/smoke.sh deploy/linux/check-peer.sh /work/
RUN --mount=type=cache,target=/root/.cache/go-build go build -o /out/ghost ./cmd/ghost

FROM almalinux:10-minimal AS canary
WORKDIR /app
COPY --from=dev /out/ghost /app/ghost
COPY config.json /app/
COPY deploy/linux/config.example.json /app/config.local.json
RUN mkdir /state && chown 10001:10001 /state
USER 10001:10001
ENV HOME=/state GHOST_STATE=/state/ghost GHOST_REALM=canary
ENTRYPOINT ["/app/ghost"]
CMD ["run", "--once", "--canary"]
