# ddns-updater-go

A dynamic DNS (DDNS) updater written in Go. It keeps the DNS records for one or more hosts
pointed at the public IP address of the machine it runs on.

Each run, ddns-updater-go:

1. Determines the current public (WAN) IP addresses of the machine, trying
   [ipify](https://www.ipify.org), the Porkbun ping API and [ifconfig.me](https://ifconfig.me)
   in order until one succeeds.
2. For each configured subdomain, looks up the IP address currently set in DNS.
3. Updates the record if it differs from the current IP address, and skips it otherwise.

The command runs once and exits; schedule it (for example with cron, a systemd timer or a
Kubernetes CronJob) to keep records up to date. It exits with a non-zero status if any host
fails to update. Logs are written to stdout as JSON.

### Supported DNS providers

| Provider  | `provider` value | IPv4 (A) | IPv6 (AAAA) | Notes |
|-----------|------------------|----------|-------------|-------|
| [Porkbun](https://porkbun.com)    | `porkbun`   | ✅ | ✅ | Requires API access to be enabled for the domain. Records that don't exist are created. Updating fails if more than one record of the same type exists for a subdomain. |
| [Namecheap](https://www.namecheap.com) | `namecheap` | ✅ | ❌ | Uses Namecheap's Dynamic DNS service, which must be enabled for the domain. The current IP is read with a normal DNS lookup. |

## Configuration

Configuration is read from `config.yaml` in the current working directory. Credentials can
also be set (or overridden) with environment variables.

### Example `config.yaml`

```yaml
ddns:
  domain: example.com
  provider: porkbun
  subdomains:
    - home
    - vpn
  set-ipv4: true
  set-ipv6: true

porkbun:
  api-key: pk1_xxxxxxxx
  secret-api-key: sk1_xxxxxxxx

namecheap:
  password: xxxxxxxx
```

### Options

| Key                      | Type          | Description |
|--------------------------|---------------|-------------|
| `ddns.domain`            | string        | The registered domain to update, for example `example.com`. |
| `ddns.provider`          | string        | The DNS provider for the domain: `porkbun` or `namecheap`. |
| `ddns.subdomains`        | list of strings | The subdomains to update, for example `home` for `home.example.com`. |
| `ddns.set-ipv4`          | bool          | Update A records with the current IPv4 address. Default `false`. |
| `ddns.set-ipv6`          | bool          | Update AAAA records with the current IPv6 address. Default `false`. Not supported by Namecheap. |
| `porkbun.api-key`        | string        | Porkbun API key. Required when `provider` is `porkbun`. |
| `porkbun.secret-api-key` | string        | Porkbun secret API key. Required when `provider` is `porkbun`. |
| `namecheap.password`     | string        | Namecheap Dynamic DNS password for the domain. Required when `provider` is `namecheap`. |

If `set-ipv4` or `set-ipv6` is enabled and no address of that type can be determined, the run fails.

### Environment variables

Environment variables take precedence over values in `config.yaml`, which lets you keep
secrets out of the file.

| Variable                 | Overrides |
|--------------------------|-----------|
| `PORKBUN_API_KEY`        | `porkbun.api-key` |
| `PORKBUN_SECRET_API_KEY` | `porkbun.secret-api-key` |
| `NAMECHEAP_PASSWORD`     | `namecheap.password` |

## Running

### From source

Requires Go 1.27 or later. From a directory containing `config.yaml`:

```sh
go run github.com/twinklehawk/ddns-updater-go@latest
```

Or, from a clone of this repository with `config.yaml` in the repository root:

```sh
go run .
```

### Docker

A container image is published to the GitHub Container Registry for each release. The
working directory in the image is `/app`, so mount the config file at `/app/config.yaml`:

```sh
docker run --rm \
  -v "$(pwd)/config.yaml:/app/config.yaml:ro" \
  -e PORKBUN_API_KEY=pk1_xxxxxxxx \
  -e PORKBUN_SECRET_API_KEY=sk1_xxxxxxxx \
  ghcr.io/twinklehawk/ddns-updater-go:latest
```

### Scheduling with cron

To check for IP changes every 10 minutes:

```cron
*/10 * * * * cd /path/to/config/dir && /usr/local/bin/ddns-updater-go
```

## Building

### Binary

```sh
go build
```

This produces a `ddns-updater-go` binary in the repository root. For a statically linked
binary (as used in the container image), disable cgo:

```sh
CGO_ENABLED=0 go build
```

### Container image

The `Dockerfile` copies a prebuilt binary into a distroless image, so build the binary first:

```sh
CGO_ENABLED=0 GOOS=linux go build
docker build -t ddns-updater-go .
```

## Development

### Testing

```sh
go test ./...
```

### Linting

Linting uses [golangci-lint](https://golangci-lint.run) with the settings in `.golangci.yaml`:

```sh
golangci-lint run ./...
```

### Mocking

Mocks are created by the [mockgen](https://github.com/uber-go/mock) utility.
Commands for generating mocks are embedded in the file containing the interface to mock as `go:generate` commands.
Mocks can be regenerated by running `go generate ./...`.

## License

[MIT](LICENSE)
