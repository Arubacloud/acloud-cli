# Network Interface

A network interface is a port on a [subnet](subnet.md), with a private IP
and a set of [security groups](securitygroup.md). Network interfaces belong
to the project. An [Elastic IP](elasticip.md) is associated with a network
interface.

## Commands

### List Network Interfaces

```bash
acloud network networkinterface list [--project-id] [--limit] [--offset]
```

**Output:**
```
NAME            ID                        PRIVATE IP       SUBNET                     STATUS
web-nic         694c11a27712ac0032dbe612  10.0.1.20        694ba1737712ac0032dbe50a   Active
```

### Get Network Interface Details

```bash
acloud network networkinterface get <network-interface-id>
```

Shows the subnet, the private IP, port security and the security groups.

### Create Network Interface

```bash
acloud network networkinterface create --name <name> --vpc-id <vpc-id> --subnet-id <subnet-id> [flags]
```

**Required Flags:**
- `--name string` - Name for the network interface (immutable)
- `--vpc-id string` - VPC of the subnet
- `--subnet-id string` - Subnet of the interface (immutable)

**Optional Flags:**
- `--private-ip string` - Private IP in the subnet (assigned by the API when omitted; immutable)
- `--security-group-id strings` - Security groups (repeatable or comma-separated)
- `--port-security` - Enable port security (default true; `--port-security=false` disables it)
- `--region string` - Region code
- `--tags strings` - Tags (comma-separated)
- `--wait` - Wait until the interface is Active

```bash
acloud network networkinterface create --name web-nic \
  --vpc-id <vpc-id> --subnet-id <subnet-id> --security-group-id <sg-id> --wait
```

### Update Network Interface

```bash
acloud network networkinterface update <network-interface-id> [flags]
```

**Flags (at least one):**
- `--tags strings` - New tags (replaces the current tags)
- `--security-group-id strings` - Replace the security groups
- `--clear-security-groups` - Remove all security groups (exclusive with `--security-group-id`)
- `--port-security` - Enable or disable port security (`--port-security=false`)
- `--wait` - Wait until the interface is Active

The name, the subnet and the private IP cannot be changed.

### Delete Network Interface

```bash
acloud network networkinterface delete <network-interface-id> [--yes] [--dry-run]
```

## Related Commands

- [Subnet](subnet.md)
- [Security Group](securitygroup.md)
- [Elastic IP](elasticip.md)
