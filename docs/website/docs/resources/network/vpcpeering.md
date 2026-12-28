# VPC Peering

A VPC peering connects two [VPCs](vpc.md) of the project so that their
subnets can reach each other. Network V2 peerings belong to the project.
Both VPCs need a [router](router.md).

The name and the two VPCs of a peering cannot be changed: only the tags can
be updated. Routes between the VPCs are handled by the routers; there are no
peering routes to manage.

## Commands

### List VPC Peerings

```bash
acloud network vpcpeering list [--project-id] [--limit] [--offset]
```

**Output:**
```
NAME            ID                        VPC 1                      VPC 2                      STATUS
prod-to-shared  694c4c817712ac0032dbe677  689307f4745108d3c6343b5a   69485a584d0cdc87949b6ff8   Active
```

### Get VPC Peering Details

```bash
acloud network vpcpeering get <peering-id>
```

### Create VPC Peering

```bash
acloud network vpcpeering create --name <name> --vpc-id <vpc-id> --peer-vpc-id <peer-vpc-id> [flags]
```

**Flags:**
- `--name string` - Name for the peering (required, immutable)
- `--vpc-id string` - First VPC (required)
- `--peer-vpc-id string` - Second VPC (required, different from `--vpc-id`)
- `--region string` - Region code
- `--tags strings` - Tags (comma-separated)
- `--wait` - Wait until the peering is Active

```bash
acloud network vpcpeering create --name prod-to-shared \
  --vpc-id <vpc-id> --peer-vpc-id <peer-vpc-id> --wait
```

### Update VPC Peering

```bash
acloud network vpcpeering update <peering-id> --tags <tags> [--wait]
```

### Delete VPC Peering

```bash
acloud network vpcpeering delete <peering-id> [--yes] [--dry-run]
```

## Related Commands

- [VPC](vpc.md)
- [Router](router.md)
