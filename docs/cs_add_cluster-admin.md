## cs add cluster-admin

Add cluster admin

### Synopsis

Grant a user cluster admin permissions (requires cluster admin).

```
cs add cluster-admin [flags]
```

### Examples

```
# Make a user cluster admin
$ cs add cluster-admin -e admin@example.com
```

### Options

```
  -e, --email string   Email of the user to make cluster admin
  -h, --help           help for cluster-admin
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

* [cs add](cs_add.md)	 - Add Codesphere resources

