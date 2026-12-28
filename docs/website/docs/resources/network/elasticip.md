# Elastic IP

An Elastic IP is a public IP address allocated on an
[internet gateway](internetgateway.md) and optionally associated with a
[network interface](networkinterface.md). Elastic IPs belong to the project
and are paid resources.

The name and the internet gateway of an Elastic IP cannot be changed after
creation. The
association can be changed at any time with `update`.

## Commands

### List Elastic IPs

```bash
acloud network elasticip list [--project-id] [--limit] [--offset]
```

**Output:**
```
NAME            ID                        ADDRESS          INTERFACE                  STATUS
web-eip         694c3b417712ac0032dbe655  203.0.113.5      694c11a27712ac0032dbe612   Active
```

### Get Elastic IP Details

```bash
acloud network elasticip get <elastic-ip-id>
```

Shows the address, the internet gateway, the associated interface and the
billing period.

### Create Elastic IP

```bash
acloud network elasticip create --name <name> \
  --vpc-id <vpc-id> --router-id <router-id> --internet-gateway-id <igw-id> [flags]
```

**Required Flags:**
- `--name string` - Name for the Elastic IP (immutable)
- `--vpc-id string`, `--router-id string`, `--internet-gateway-id string` -
  The internet gateway the IP is allocated on (immutable)

**Optional Flags:**
- `--network-interface-id string` - Associate the IP with this network interface
- `--billing-period string` - `Hour` (default), `Month` or `Year`
- `--region string` - Region code
- `--tags strings` - Tags (comma-separated)
- `--wait` - Wait until the Elastic IP is Active

```bash
acloud network elasticip create --name web-eip \
  --vpc-id <vpc-id> --router-id <router-id> --internet-gateway-id <igw-id> \
  --network-interface-id <nic-id> --wait
```

### Update Elastic IP

```bash
acloud network elasticip update <elastic-ip-id> [flags]
```

**Flags (at least one):**
- `--tags strings` - New tags (replaces the current tags)
- `--network-interface-id string` - Associate the IP with this network interface
- `--disassociate` - Remove the association (exclusive with `--network-interface-id`)
- `--wait` - Wait until the Elastic IP is Active

Without `--network-interface-id` or `--disassociate` the association is left
as it is: updating the tags never disassociates the IP.

```bash
acloud network elasticip update <eip-id> --tags production
acloud network elasticip update <eip-id> --network-interface-id <other-nic-id>
acloud network elasticip update <eip-id> --disassociate
```

### Delete Elastic IP

```bash
acloud network elasticip delete <elastic-ip-id> [--yes] [--dry-run]
```

## Related Commands

- [Internet Gateway](internetgateway.md)
- [Network Interface](networkinterface.md)
