## cs delete idp-mapping

Delete IdP organization mapping

### Synopsis

Delete the mapping of an identity provider claim to an organization (requires cluster admin).

```
cs delete idp-mapping [flags]
```

### Examples

```
# Delete the mapping for the developers group
$ cs delete idp-mapping --claim-key groups --claim-value developers
```

### Options

```
      --claim-key string     Identity provider claim key, e.g. groups
      --claim-value string   Identity provider claim value, e.g. developers
  -h, --help                 help for idp-mapping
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

