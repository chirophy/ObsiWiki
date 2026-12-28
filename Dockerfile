FROM --platform=$BUILDPLATFORM node:24-alpine AS ui
WORKDIR /src
COPY package*.json ./
RUN npm ci --ignore-scripts --no-fund --no-audit
COPY index.html vite.config.js ./
COPY web ./web
COPY public ./public
RUN npm test && npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go routing.go ids.go links.go ./
COPY --from=ui /src/dist ./dist
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /wiki .

FROM scratch
COPY --from=server /wiki /wiki
ENV HOST=0.0.0.0 PORT=8138 VAULT_DIR=/vault
USER 65532:65532
EXPOSE 8138
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 CMD ["/wiki", "healthcheck"]
ENTRYPOINT ["/wiki"]
