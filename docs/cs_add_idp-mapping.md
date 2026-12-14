## cs add idp-mapping

Add IdP organization mapping

### Synopsis

Map an identity provider claim to an organization (requires cluster admin).

Users with a matching claim are assigned to the organization. Select the organization using --org or CS_ORG_ID.

```
cs add idp-mapping [flags]
```

### Examples

```
# Assign users in the developers group to an organization
$ cs add idp-mapping --org <orgId> --claim-key groups --claim-value developers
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

* [cs add](cs_add.md)	 - Add Codesphere resources

