# VPC Network (Virtual Private Cloud Network)

Virtual Private Clouds provide isolated network environments for your cloud
resources. A Network V2 VPC has an IPv4 address space (CIDR) from which its
subnets are carved, and can have one [router](router.md).

The name and the address space of a VPC cannot be changed after creation:
only the tags can be updated.

## Commands

### List VPCs

```bash
acloud network vpc list [flags]
```

**Flags:**
- `--project-id string` - Project ID (uses context if not specified)
- `--limit int32` - Maximum number of results to return (0 = no limit)
- `--offset int32` - Number of results to skip

**Output:**
```
NAME            ID                        CIDR               REGION          STATUS
production-vpc  689307f4745108d3c6343b5a  10.0.0.0/16        ITBG-Bergamo    Active
```

### Get VPC Details

```bash
acloud network vpc get <vpc-id> [flags]
```

**Output:**
```
VPC Details:
============
ID:              689307f4745108d3c6343b5a
URI:             /projects/.../providers/Aruba.Network/vpcs/689307f4745108d3c6343b5a
Name:            production-vpc
Region:          ITBG-Bergamo
CIDR:            10.0.0.0/16
Subnet Prefix:   min 20, max 28, default 24
Billing Period:  Hour
Router:          /projects/.../vpcs/689307f4745108d3c6343b5a/routers/6893...
Linked Resources: 3
Creation Date:   06-08-2026 07:44:52
Created By:      aru-297647
Tags:            [production]
Status:          Active
```

### Create VPC

```bash
acloud network vpc create [flags]
```

**Required Flags:**
- `--name string` - Name for the VPC (immutable)
- `--cidr string` - IPv4 address space of the VPC, e.g. `10.0.0.0/16` (immutable)

**Optional Flags:**
- `--project-id string` - Project ID (uses context if not specified)
- `--region string` - Region code (e.g., ITBG-Bergamo); the API default when omitted
- `--subnet-prefix-min int`, `--subnet-prefix-max int`, `--subnet-prefix-default int` -
  Prefix lengths allowed for the subnets of the VPC; set all three or none
  (`min <= default <= max`, 1-32)
- `--billing-period string` - `Hour` (default), `Month` or `Year`
- `--tags strings` - Tags (comma-separated)
- `--wait` - Wait until the VPC is Active

**Examples:**
```bash
acloud network vpc create --name prod-vpc --cidr 10.0.0.0/16

acloud network vpc create --name prod-vpc --cidr 10.0.0.0/16 \
  --subnet-prefix-min 20 --subnet-prefix-max 28 --subnet-prefix-default 24 \
  --tags production,network --wait
```

### Update VPC

Only the tags of a VPC can be changed. `--tags` replaces all the tags.

```bash
acloud network vpc update <vpc-id> --tags <tags> [flags]
```

**Flags:**
- `--tags strings` - New tags (required)
- `--wait` - Wait until the VPC is Active

```bash
acloud network vpc update 689307f4745108d3c6343b5a --tags production,critical
```

### Delete VPC

```bash
acloud network vpc delete <vpc-id> [flags]
```

**Flags:**
- `--yes`, `-y` - Skip the confirmation prompt
- `--dry-run` - Check that the VPC exists without deleting it

A VPC with subnets, a router or other linked resources cannot be deleted
(409): delete those first.

## VPC States

| State | Description |
|-------|-------------|
| `InCreation` | The VPC is being created; it cannot be updated yet |
| `Active` | The VPC is ready |
| `Updating` | An update is in progress |
| `Deleting` | The VPC is being deleted |
| `Failed` | Provisioning failed |

## Related Commands

- [Subnet](subnet.md) - Subnets of a VPC
- [Router](router.md) - The router of a VPC
- [VPC Peering](vpcpeering.md) - Connect two VPCs
