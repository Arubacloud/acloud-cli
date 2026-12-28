# Security Group

Security groups hold [security rules](securityrule.md) and are applied to
[network interfaces](networkinterface.md). Network V2 security groups belong
to the project, not to a VPC: a security group can be used by interfaces of
any VPC of the project.

## Commands

### List Security Groups

```bash
acloud network securitygroup list [--project-id] [--limit] [--offset]
```

### Get Security Group Details

```bash
acloud network securitygroup get <securitygroup-id>
```

Shows whether the group is stateful.

### Create Security Group

```bash
acloud network securitygroup create --name <name> [flags]
```

**Flags:**
- `--name string` - Name for the security group (required)
- `--region string` - Region code
- `--tags strings` - Tags (comma-separated)
- `--wait` - Wait until the security group is Active

```bash
acloud network securitygroup create --name web-sg --wait
```

### Update Security Group

```bash
acloud network securitygroup update <securitygroup-id> [--name] [--tags] [--wait]
```

The security group is the only Network V2 resource whose name can be
changed after creation.

```bash
acloud network securitygroup update <securitygroup-id> --name web-sg-v2
```

### Delete Security Group

```bash
acloud network securitygroup delete <securitygroup-id> [--yes] [--dry-run]
```

A security group used by network interfaces cannot be deleted (409).

## Related Commands

- [Security Rule](securityrule.md)
- [Network Interface](networkinterface.md)
