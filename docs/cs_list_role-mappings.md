## cs list role-mappings

List OIDC role mappings

### Synopsis

List the OIDC role mappings of an organization. Select the organization using --org or CS_ORG_ID.

```
cs list role-mappings [flags]
```

### Examples

```
# List all OIDC role mappings of an organization
$ cs list role-mappings --org <orgId>
```

### Options

```
  -h, --help   help for role-mappings
```

### Options inherited from parent commands

```
  -a, --api string           URL of Codesphere API (can also be CS_API)
  -g, --org string           Organization ID (relevant for some commands)
  -o, --output string        Output format (table, json, yaml) (default "table")
  -G, --resource-group int   Resource group ID (relevant for some commands, can also be CS_RESOURCE_GROUP_ID; legacy --team, -t and CS_TEAM_ID still work) (default -1)
  -v, --verbose              Verbose output
  -w, --workspace int        Workspace ID (relevant for some commands, can also be CS_WORKSPACE_ID) (default -1)
```

### SEE ALSO

* [cs list](cs_list.md)	 - List resources

