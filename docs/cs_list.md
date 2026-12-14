## cs list

List resources

### Synopsis

List resources available in Codesphere

### Examples

```
# List all workspaces
$ cs list workspaces
```

### Options

```
  -h, --help            help for list
  -o, --output string   Output format (table, json, yaml) (default "table")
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

* [cs](cs.md)	 - The Codesphere CLI
* [cs list baseimages](cs_list_baseimages.md)	 - List baseimages
* [cs list idp-mappings](cs_list_idp-mappings.md)	 - List IdP organization mappings
* [cs list landscape-logs](cs_list_landscape-logs.md)	 - Retrieve run logs from services
* [cs list organization](cs_list_organization.md)	 - List organizations
* [cs list organization-members](cs_list_organization-members.md)	 - List organization members
* [cs list plans](cs_list_plans.md)	 - List available plans
* [cs list resource-group-members](cs_list_resource-group-members.md)	 - List resource group members
* [cs list resource-groups](cs_list_resource-groups.md)	 - List resource groups
* [cs list role-mappings](cs_list_role-mappings.md)	 - List OIDC role mappings
* [cs list ssh-keys](cs_list_ssh-keys.md)	 - List the public SSH keys on your account
* [cs list workspaces](cs_list_workspaces.md)	 - List workspaces

