## cs delete organization

Delete organization

### Synopsis

Delete an organization after confirmation (requires cluster admin).

The organization must not contain resource groups anymore. Its members, IdP mappings and role mappings are deleted with it.
Select the organization using --org or CS_ORG_ID.
Confirmation can be given interactively or with the --yes flag.

```
cs delete organization [flags]
```

### Examples

```
# Delete an organization after interactive confirmation
$ cs delete organization --org <orgId>

# Delete an organization without confirmation prompt
$ cs delete organization --org <orgId> --yes
```

### Options

```
  -h, --help   help for organization
      --yes    Confirm deletion of organization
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

