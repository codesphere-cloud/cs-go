## cs list organization

List organizations

### Synopsis

List organizations available in Codesphere

```
cs list organization [flags]
```

### Examples

```
# List organizations you are a member of
$ cs list org 

# List all organizations on the cluster (requires cluster admin)
$ cs list org -A
```

### Options

```
  -A, --all    List all organizations on the cluster (requires cluster admin)
  -h, --help   help for organization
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

