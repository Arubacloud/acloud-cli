# Network Resources

The `network` category provides commands for managing network resources in Aruba Cloud.

:::info Network V2
Starting with acloud 2.0, `vpc`, `subnet`, `router`, `internetgateway`,
`networkinterface`, `securitygroup`, `securityrule`, `elasticip` and
`vpcpeering` use **Network V2** (API version 2.0). To manage Network V1
resources, use acloud 1.x. `vpntunnel`, `vpnroute` and `loadbalancer` are
unchanged.

Network V1 resources of the project also appear in `list` and `get`, but
they are read-only through Network V2: changing or deleting them, or using
them as a reference for a V2 resource, fails with
`NETWORK.REFERENCE.VERSION_MISMATCH`.
:::

## Resource Model

```
project
├── vpc                        (address space, billing period)
│   ├── subnet                 (CIDR, gateway, DHCP, optional router)
│   └── router                 (one per VPC)
│       └── internetgateway    (one per router, paid)
├── networkinterface           (a port on a subnet, with security groups)
├── securitygroup              (project scoped)
│   └── securityrule           (immutable)
├── elasticip                  (allocated on an internet gateway, paid)
└── vpcpeering                 (between two VPCs of the project)
```

A typical setup: a VPC, a router in the VPC, subnets routed by the router,
an internet gateway on the router, network interfaces on the subnets, and
Elastic IPs on the gateway associated with the interfaces.

Parent resources are given as positional arguments (for example
`acloud network subnet get <vpc-id> <subnet-id>`). Other references are
flags named after the resource (`--router-id`, `--subnet-id`,
`--security-group-id`, `--network-interface-id`, ...).

## Available Resources

| Resource | Scope | Commands | Documentation |
|----------|-------|----------|---------------|
| VPC | project | create, get, update (tags), delete, list | [vpc](network/vpc.md) |
| Subnet | VPC | create, get, update, delete, list | [subnet](network/subnet.md) |
| Router | VPC | create, get, update (tags), delete, list | [router](network/router.md) |
| Internet Gateway | router | create, get, update (tags), delete, list | [internetgateway](network/internetgateway.md) |
| Network Interface | project | create, get, update, delete, list | [networkinterface](network/networkinterface.md) |
| Security Group | project | create, get, update, delete, list | [securitygroup](network/securitygroup.md) |
| Security Rule | security group | create, get, delete, list | [securityrule](network/securityrule.md) |
| Elastic IP | project | create, get, update, delete, list | [elasticip](network/elasticip.md) |
| VPC Peering | project | create, get, update (tags), delete, list | [vpcpeering](network/vpcpeering.md) |
| Load Balancer | project | get, list | [loadbalancer](network/loadbalancer.md) |
| VPN Tunnel | project | create, get, update, delete, list | [vpntunnel](network/vpntunnel.md) |
| VPN Route | VPN tunnel | create, get, update, delete, list | [vpnroute](network/vpnroute.md) |

## Quick Start

```bash
# 1. VPC with its address space
acloud network vpc create --name prod-vpc --cidr 10.0.0.0/16 --wait

# 2. Router (one per VPC)
acloud network router create <vpc-id> --name prod-router --wait

# 3. Subnet routed by the router
acloud network subnet create <vpc-id> --name web --cidr 10.0.1.0/24 \
  --router-id <router-id> --wait

# 4. Internet gateway on the router
acloud network internetgateway create <vpc-id> <router-id> --name prod-igw --wait

# 5. Security group and rule
acloud network securitygroup create --name web-sg --wait
acloud network securityrule create <securitygroup-id> --name allow-https \
  --direction Ingress --protocol TCP --port 443 --remote-cidr 0.0.0.0/0

# 6. Network interface on the subnet
acloud network networkinterface create --name web-nic \
  --vpc-id <vpc-id> --subnet-id <subnet-id> --security-group-id <securitygroup-id> --wait

# 7. Elastic IP on the gateway, associated with the interface
acloud network elasticip create --name web-eip \
  --vpc-id <vpc-id> --router-id <router-id> --internet-gateway-id <igw-id> \
  --network-interface-id <nic-id> --wait
```

Delete in the reverse order: Elastic IPs, network interfaces, internet
gateway, subnets, router, VPC. A resource that is still referenced is not
deleted (the API answers 409 with the linked resources).

## Common Patterns

### Using Project Context

All network commands support project context. Set a context to avoid specifying `--project-id` every time:

```bash
acloud context use my-project
acloud network vpc list
```

### Updates

`update` reads the resource, changes the fields you pass and sends the whole
resource back. Fields you do not pass are kept as they are. Some fields can
only be set at creation (for example the VPC address space, the subnet CIDR,
the router edition, the internet gateway of an Elastic IP): see each page
for the fields that can be updated.

`--tags` replaces all the tags of the resource.

Names cannot be changed after creation, except for security groups
(`securitygroup update --name`).

### Regions

`--region` is optional for Network V2 resources: when omitted, the API uses
the default region. Supported regions:
- `ITBG-Bergamo` - Italy, Bergamo

### Waiting for Provisioning

Pass `--wait` to `create` and `update` to block until the resource is
`Active` (use the global `--timeout` flag to change the deadline).

### Shell Auto-completion

Resource IDs, including parent IDs in positional slots, are completed with TAB:

```bash
acloud network subnet get <TAB>            # VPC IDs
acloud network subnet get <vpc-id> <TAB>   # subnet IDs of the VPC
```

### Deleting

`delete` asks for confirmation; pass `--yes` (`-y`) in scripts. `--dry-run`
checks that the resource exists without deleting it.

## Troubleshooting

### "Cannot update resource while in InCreation state"

Wait for the resource to become `Active` (or create it with `--wait`).

### `NETWORK.REFERENCE.VERSION_MISMATCH`

The resource, or a resource it references, is a Network V1 resource (404
when the V1 resource is in the path, 400 when it is referenced in the
request body). V1 resources are read-only through the V2 API: manage them
with acloud 1.x.

### 409 on delete

The resource is still used by other resources (for example a VPC with
subnets, or a subnet with network interfaces). Delete those first.

## Related Documentation

- [VPC](network/vpc.md)
- [Subnet](network/subnet.md)
- [Router](network/router.md)
- [Internet Gateway](network/internetgateway.md)
- [Network Interface](network/networkinterface.md)
- [Security Group](network/securitygroup.md)
- [Security Rule](network/securityrule.md)
- [Elastic IP](network/elasticip.md)
- [VPC Peering](network/vpcpeering.md)
- [Load Balancer](network/loadbalancer.md)
- [VPN Tunnel](network/vpntunnel.md)
- [VPN Route](network/vpnroute.md)
- [Context Management](../configuration.md#context-management)
