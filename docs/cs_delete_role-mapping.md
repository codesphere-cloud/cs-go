## cs delete role-mapping

Delete OIDC role mapping

### Synopsis

Delete an OIDC role mapping of an organization. Select the organization using --org or CS_ORG_ID.

```
cs delete role-mapping [flags]
```

### Examples

```
# Delete a role mapping
$ cs delete role-mapping --org <orgId> --claim-key groups --claim-value developers --resource-type resource_group --resource-id 42 --relation member
```

### Options

```
      --claim-key string       Identity provider claim key, e.g. groups
      --claim-value string     Identity provider claim value, e.g. developers
  -h, --help                   help for role-mapping
      --relation string        Role granted on the resource (owner, member, admin, editor, viewer)
      --resource-id string     ID of the resource the role applies to
      --resource-type string   Resource type (organization, resource_group, workspace)
```

### Options inherited from parent commands

```
  -a, --api string           URL of Codesphere API (can also be CS_API)
  -g, --org string           Organization ID (relevant for some commands)
  -G, --resource-group int   Resource group ID (relevant for some commands, can also be CS_RESOURCE_GROUP_ID; legacy --team, -t and CS_TEAM_ID still work) (default -1)
  -v, --verbose              Verbose output
  -w, --workspace int        Workspace ID (relevant for some commands, can also be CS_WORKSPACE_ID) (default -1)
```

### SEE ALSO

* [cs delete](cs_delete.md)	 - Delete Codesphere resources

