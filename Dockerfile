FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

LABEL org.opencontainers.image.title=ddns-updater-go
LABEL org.opencontainers.image.url=https://github.com/twinklehawk/ddns-updater-go
LABEL org.opencontainers.image.source=https://github.com/twinklehawk/ddns-updater-go
LABEL org.opencontainers.image.description="DDNS Updater Go"
LABEL org.opencontainers.image.licenses=MIT

WORKDIR /app
COPY ddns-updater-go ./

CMD ["./ddns-updater-go"]
