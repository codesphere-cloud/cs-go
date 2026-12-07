## cs list preview-comments

List preview comments of a workspace

### Synopsis

List the comment threads on the deployed frontend (preview) of a workspace,
oldest first, with their replies and resolution.

The table shows the first line of each comment. Use -o json or -o yaml
for the full text and the replies.

Needs the preview comments feature on the Codesphere instance. Where it is
off, the API answers with 404.

```
cs list preview-comments [flags]
```

### Examples

```
# List all preview comments of a workspace
$ cs list preview-comments -w <workspaceId>

# List the preview comments on one page
$ cs list preview-comments -w <workspaceId> --path /pricing

# List preview comments with their replies in JSON format
$ cs list preview-comments -w <workspaceId> -o json
```

### Options

```
  -h, --help          help for preview-comments
      --path string   Only list the comments on this page, e.g. /pricing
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

