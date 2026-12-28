# Subnet

Subnets divide the address space of a [VPC](vpc.md). A Network V2 subnet has
a CIDR, a gateway and DHCP settings, and can be connected to the
[router](router.md) of its VPC.

The VPC is the first positional argument of every subnet command.

## Commands

### List Subnets

```bash
acloud network subnet list <vpc-id> [flags]
```

**Flags:** `--project-id`, `--limit`, `--offset`

### Get Subnet Details

```bash
acloud network subnet get <vpc-id> <subnet-id> [flags]
```

**Output:**
```
Subnet Details:
===============
ID:              694ba1737712ac0032dbe50a
URI:             /projects/.../vpcs/6949.../subnets/694ba1737712ac0032dbe50a
Name:            web
Region:          ITBG-Bergamo
CIDR:            10.0.1.0/24
Gateway Mode:    Auto
Gateway IP:      10.0.1.1
Router:          /projects/.../vpcs/6949.../routers/694a...
Router IP:       10.0.1.1
DHCP Ranges:     [10.0.1.10-10.0.1.200]
DHCP DNS:        [1.1.1.1]
DHCP Routes:     []
Creation Date:   ...
Created By:      ...
Tags:            []
Status:          Active
```

### Create Subnet

```bash
acloud network subnet create <vpc-id> [flags]
```

**Required Flags:**
- `--name string` - Name for the subnet (immutable)
- `--cidr string` - Subnet CIDR inside the VPC address space, e.g. `10.0.1.0/24` (immutable)

**Optional Flags:**
- `--region string` - Region code
- `--gateway-mode string` - `Auto` (default), `Explicit` or `None` (immutable)
- `--gateway-ip string` - Gateway IP; implies `--gateway-mode Explicit`
- `--router-id string` - Connect the subnet to this router of the VPC
- `--dhcp-range strings` - DHCP allocation ranges as `start-end` (repeatable)
- `--dhcp-dns strings` - DNS servers announced by DHCP
- `--dhcp-routes strings` - Host routes as `destination:next-hop`
- `--tags strings` - Tags (comma-separated)
- `--wait` - Wait until the subnet is Active

A subnet with `--gateway-mode None` cannot be connected to a router.

**Examples:**
```bash
acloud network subnet create <vpc-id> --name web --cidr 10.0.1.0/24 --router-id <router-id>

acloud network subnet create <vpc-id> --name db --cidr 10.0.2.0/24 \
  --gateway-ip 10.0.2.254 \
  --dhcp-range 10.0.2.10-10.0.2.100 \
  --dhcp-dns 1.1.1.1,8.8.8.8 \
  --dhcp-routes 192.168.0.0/24:10.0.2.1
```

### Update Subnet

```bash
acloud network subnet update <vpc-id> <subnet-id> [flags]
```

**Flags (at least one):**
- `--tags strings` - New tags (replaces the current tags)
- `--router-id string` - Connect the subnet to this router
- `--disconnect-router` - Disconnect the subnet from its router (exclusive with `--router-id`)
- `--dhcp-dns strings` - Replace the DHCP DNS servers (`--dhcp-dns ""` removes them)
- `--dhcp-routes strings` - Replace the DHCP host routes (`--dhcp-routes ""` removes them)
- `--wait` - Wait until the subnet is Active

The name, the CIDR, the gateway and the DHCP ranges cannot be changed. Fields you do
not pass are kept.

```bash
acloud network subnet update <vpc-id> <subnet-id> --disconnect-router
acloud network subnet update <vpc-id> <subnet-id> --dhcp-dns 9.9.9.9
```

### Delete Subnet

```bash
acloud network subnet delete <vpc-id> <subnet-id> [--yes] [--dry-run]
```

A subnet with network interfaces cannot be deleted (409).

## Related Commands

- [VPC](vpc.md)
- [Router](router.md)
- [Network Interface](networkinterface.md)
