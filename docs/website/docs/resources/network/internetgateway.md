# Internet Gateway

An internet gateway gives a [router](router.md) access to an external
network. [Elastic IPs](elasticip.md) are allocated on an internet gateway.
A router has at most one internet gateway. Internet gateways are paid
resources.

The VPC and the router are the first two positional arguments of every
internet gateway command.

## Commands

### List Internet Gateways

```bash
acloud network internetgateway list <vpc-id> <router-id> [--project-id] [--limit] [--offset]
```

### Get Internet Gateway Details

```bash
acloud network internetgateway get <vpc-id> <router-id> <internet-gateway-id>
```

Shows the external network (kind, URI and IP) and the billing period.

### Create Internet Gateway

```bash
acloud network internetgateway create <vpc-id> <router-id> --name <name> [flags]
```

**Flags:**
- `--name string` - Name for the internet gateway (required, immutable)
- `--external-network-kind string` - `Platform` (default) or `Dedicated` (immutable)
- `--external-network-uri string` - URI of the dedicated network (required with `Dedicated`)
- `--external-network-ip string` - IP on the dedicated network (optional, `Dedicated` only)
- `--billing-period string` - `Hour` (default), `Month` or `Year`
- `--region string` - Region code
- `--tags strings` - Tags (comma-separated)
- `--wait` - Wait until the internet gateway is Active

```bash
acloud network internetgateway create <vpc-id> <router-id> --name prod-igw --wait
```

### Update Internet Gateway

```bash
acloud network internetgateway update <vpc-id> <router-id> <internet-gateway-id> --tags <tags> [--wait]
```

Only the tags can be changed (`--tags` replaces them): the name and the
external network are immutable.

### Delete Internet Gateway

```bash
acloud network internetgateway delete <vpc-id> <router-id> <internet-gateway-id> [--yes] [--dry-run]
```

An internet gateway with Elastic IPs cannot be deleted (409).

## Related Commands

- [Router](router.md)
- [Elastic IP](elasticip.md)
