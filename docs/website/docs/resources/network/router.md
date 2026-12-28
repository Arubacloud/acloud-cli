# Router

A router connects the [subnets](subnet.md) of a [VPC](vpc.md) and carries
its [internet gateway](internetgateway.md). A VPC has at most one router.

The VPC is the first positional argument of every router command.

## Commands

### List Routers

```bash
acloud network router list <vpc-id> [--project-id] [--limit] [--offset]
```

**Output:**
```
NAME            ID                        EDITION    SUBNETS    STATUS
prod-router     694a0c2e7712ac0032dbe4f1  Basic      2          Active
```

### Get Router Details

```bash
acloud network router get <vpc-id> <router-id>
```

Shows the edition, the URIs of the connected subnets and of the internet
gateway.

### Create Router

```bash
acloud network router create <vpc-id> --name <name> [flags]
```

**Flags:**
- `--name string` - Name for the router (required, immutable)
- `--edition string` - `Basic` (default) or `Advanced` (immutable)
- `--region string` - Region code
- `--tags strings` - Tags (comma-separated)
- `--wait` - Wait until the router is Active

```bash
acloud network router create <vpc-id> --name prod-router --wait
```

Subnets are connected to the router from the subnet side
(`acloud network subnet create|update ... --router-id <router-id>`).

### Update Router

```bash
acloud network router update <vpc-id> <router-id> --tags <tags> [--wait]
```

Only the tags can be changed (`--tags` replaces them): the name and the
edition are immutable.

### Delete Router

```bash
acloud network router delete <vpc-id> <router-id> [--yes] [--dry-run]
```

A router with connected subnets or an internet gateway cannot be deleted (409).

## Related Commands

- [Subnet](subnet.md)
- [Internet Gateway](internetgateway.md)
