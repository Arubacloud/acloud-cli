# Security Rule

Security rules are the firewall rules of a [security group](securitygroup.md).
A rule matches traffic by direction, IP version, protocol, ports (TCP/UDP)
or ICMP type and code, and remote side (a CIDR or another security group).

Network V2 security rules are immutable: there is no `update` command. To
change a rule, create the new one and delete the old one.

The security group is the first positional argument of every rule command.

## Commands

### List Security Rules

```bash
acloud network securityrule list <securitygroup-id> [--project-id] [--limit] [--offset]
```

**Output:**
```
NAME            ID                        DIRECTION  PROTOCOL  PORTS      REMOTE          STATUS
allow-https     694c2a017712ac0032dbe633  Ingress    TCP       443        0.0.0.0/0       Active
```

### Get Security Rule Details

```bash
acloud network securityrule get <securitygroup-id> <securityrule-id>
```

### Create Security Rule

```bash
acloud network securityrule create <securitygroup-id> --name <name> --direction <dir> --protocol <proto> [flags]
```

**Required Flags:**
- `--name string` - Name for the rule
- `--direction string` - `Ingress` or `Egress`
- `--protocol string` - `ANY`, `TCP`, `UDP` or `ICMP`

**Optional Flags:**
- `--ip-version string` - `IPv4` (default) or `IPv6`
- `--port string` - Port (`443`), range (`8000-8080`) or `*` for all ports; TCP and UDP only
- `--icmp-type int`, `--icmp-code int` - ICMP type and code (0-255); ICMP only
- `--remote-cidr string` - Remote CIDR, e.g. `0.0.0.0/0`
- `--remote-security-group-id string` - Remote security group (exclusive with `--remote-cidr`)
- `--region string` - Region code
- `--tags strings` - Tags (comma-separated)

**Examples:**
```bash
# HTTPS from anywhere
acloud network securityrule create <sg-id> --name allow-https \
  --direction Ingress --protocol TCP --port 443 --remote-cidr 0.0.0.0/0

# Port range from another security group
acloud network securityrule create <sg-id> --name app-ports \
  --direction Ingress --protocol TCP --port 8000-8080 --remote-security-group-id <other-sg-id>

# Ping
acloud network securityrule create <sg-id> --name allow-ping \
  --direction Ingress --protocol ICMP --icmp-type 8 --icmp-code 0 --remote-cidr 10.0.0.0/8

# All outbound IPv6 traffic
acloud network securityrule create <sg-id> --name egress-v6 \
  --direction Egress --protocol ANY --ip-version IPv6 --remote-cidr ::/0
```

### Delete Security Rule

```bash
acloud network securityrule delete <securitygroup-id> <securityrule-id> [--yes] [--dry-run]
```

## Related Commands

- [Security Group](securitygroup.md)
