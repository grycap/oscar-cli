![OSCAR-CLI logo](images/oscar-cli.png)

[![build](https://github.com/grycap/oscar-cli/actions/workflows/main.yaml/badge.svg)](https://github.com/grycap/oscar-cli/actions/workflows/main.yaml)
[![Go Report Card](https://goreportcard.com/badge/github.com/grycap/oscar-cli)](https://goreportcard.com/report/github.com/grycap/oscar-cli)
[![go.dev reference](https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white&style=flat)](https://pkg.go.dev/github.com/grycap/oscar-cli/v2)
[![License](https://img.shields.io/github/license/grycap/oscar-cli)](https://github.com/grycap/oscar-cli/blob/main/LICENSE)

OSCAR-CLI provides a command line interface to interact with [OSCAR](https://github.com/grycap/oscar) clusters in a simple way. It supports service management, workflows definition from FDL (Functions Definition Language) files and the ability to manage files from OSCAR's compatible storage providers (MinIO, Amazon S3 and Onedata). The folder [`example-workflow`](https://github.com/grycap/oscar-cli/tree/main/example-workflow) contains all the necessary files to create a simple workflow to test the tool. 

## Download

### Releases

The easy way to download OSCAR-CLI is through the github [releases page](https://github.com/grycap/oscar-cli/releases). There are binaries for multiple platforms and OS. If you need a binary for another platform, please open an [issue](https://github.com/grycap/oscar-cli/issues).

### Install from source

If you have [go](https://golang.org/doc/install) installed and [configured](https://github.com/golang/go/wiki/SettingGOPATH), you can get it from source directly by executing:

```sh
go install github.com/grycap/oscar-cli/v2@latest
```

## Available commands

The documentation is available on [OSCAR's web for CLI](https://docs.oscar.grycap.net/oscar-cli/). A [video tutorial](https://youtu.be/itaKJyd9QX4) is available on YouTube.

  - [apply](#apply)
  - [cluster](#cluster)
    - [add](#add)
    - [default](#default)
    - [info](#info)
    - [list](#list)
    - [delete](#delete)
  - [hub](#hub)
    - [list](#list-2)
    - [deploy](#deploy)
    - [validate](#validate)
  - [service](#service)
    - [get](#get)
    - [list](#list-1)
    - [delete](#delete-1)
    - [run](#run)
    - [logs list](#logs-list)
    - [logs get](#logs-get)
    - [logs delete](#logs-delete)
    - [get-file](#get-file)
    - [put-file](#put-file)
    - [list-files](#list-files)
  - [bucket](#bucket)
    - [list](#list-3)
  - [interactive](#interactive)
  - [version](#version)
  - [help](#help)

### apply

Apply a FDL file to create or edit services in clusters.

```
Usage:
  oscar-cli apply FDL_FILE [flags]

Aliases:
  apply, a

Flags:
  -c, --cluster string  override the cluster id defined in the FDL file
      --default         override the cluster id defined in config file
      --env-file string load environment variables and secrets from a dotenv file
  -h, --help            help for apply
  -n, --name string     override the OSCAR service and primary bucket names during deployment

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

When `--env-file` is provided, matching keys override values declared under
`environment.variables` and `environment.secrets` in the FDL. Keys that are not
declared in the FDL are ignored, so the same dotenv file can be reused across
different service deployments.

### cluster

Manages the configuration of clusters.

#### Subcommands

##### add

Add a new existing cluster to oscar-cli.

```
Usage:
  oscar-cli cluster add IDENTIFIER ENDPOINT {USERNAME {PASSWORD | --password-stdin} | --oidc-account-name ACCOUNT} [flags]

Aliases:
  add, a

Flags:
      --disable-ssl                disable verification of ssl certificates for the added cluster
  -h, --help                       help for add
  -o, --oidc-account-name string   OIDC account name to authenticate using oidc-agent. Note that oidc-agent must be started and properly configured
                                   (See: https://indigo-dc.gitbook.io/oidc-agent/)
      --password-stdin             take the password from stdin

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### default

Show or set the default cluster.

```
Usage:
  oscar-cli cluster default [flags]

Aliases:
  default, d

Flags:
  -h, --help         help for default
  -s, --set string   set a default cluster by passing its IDENTIFIER

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### info

Show information of an OSCAR cluster.

```
Usage:
  oscar-cli cluster info [flags]

Aliases:
  info, i

Flags:
  -c, --cluster string   set the cluster
  -h, --help             help for info

Global Flags:
      --config string   set the location of the config file (YAML or JSON)

##### status

Show the status reported by the OSCAR Manager API, including node metrics, deployment readiness and MinIO statistics.

```
Usage:
  oscar-cli cluster status [flags]

Aliases:
  status, s

Flags:
  -c, --cluster string   set the cluster
  -o, --output string    output format (yaml or json) (default "yaml")
  -h, --help             help for status

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### list

List the configured OSCAR clusters.

```
Usage:
  oscar-cli cluster list [flags]

Aliases:
  list, ls

Flags:
  -h, --help   help for list

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### delete

Delete a cluster from the configuration file.

```
Usage:
  oscar-cli cluster delete IDENTIFIER [flags]

Aliases:
  delete, d, del, remove, rm

Flags:
  -h, --help   help for delete

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

### hub

Browse curated service definitions published in OSCAR Hub.

#### Subcommands

##### list

List curated OSCAR services available in the Hub.

```
Usage:
  oscar-cli hub list [flags]

Aliases:
  list, ls

Flags:
      --json          print the list in JSON format
      --owner string  GitHub owner that hosts the curated services (default "grycap")
      --path string   subdirectory inside the repository that contains the services
      --ref string    Git reference (branch, tag, or commit) to query (default "main")
      --repo string   GitHub repository that hosts the curated services (default "oscar-hub")

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### deploy

Deploy a curated OSCAR service into a configured cluster.

```
Usage:
  oscar-cli hub deploy SERVICE-SLUG [flags]

Flags:
  -c, --cluster string    set the cluster
      --env-file string   load environment variables and secrets from a dotenv file
      --local-path string  use a local directory containing the RO-Crate metadata instead of fetching it from GitHub
      --owner string      GitHub owner that hosts the curated services (default "grycap")
      --path string       subdirectory inside the repository that contains the services
      --preview           show the resolved service FDL in YAML (secrets redacted) without accessing a cluster
      --ref string        Git reference (branch, tag, or commit) to query (default "main")
  -n, --name string       override the OSCAR service and primary bucket names during deployment
      --repo string       GitHub repository that hosts the curated services (default "oscar-hub")

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

When `--env-file` is provided, matching keys override values declared under
`environment.variables` and `environment.secrets` in the service FDL. Keys that
are not declared by the service are ignored.

For OSCAR Agent Profile 1.1 crates, `hub deploy` resolves `agentSoul` and
`agentSkills` from the crate's local RO-Crate files into declared `AGENT_SOUL`
and `AGENT_SKILLS` variables. Skills are sorted by `@id` and joined with two
newlines. `--env-file` values take precedence over the crate defaults. Use
`--preview` to inspect the resolved FDL, including embedded script and guidance
as readable multiline YAML. It applies `--name` to the service and storage paths,
redacts declared secrets and fields with credential-like names, and neither
requires a cluster configuration nor contacts the OSCAR API. If the FDL has
multiple services, preview and deploy use the same one: the first nonempty
entry in FDL order, choosing the lexicographically first cluster key within
that entry. It shows the source FDL prepared for deployment, not the
cluster-enriched HTTP payload.
Free-form text such as scripts or agent guidance may still contain sensitive
instructions; redirect preview output only to a safe location. An unresolved
`YOUR_AGENT_SOUL` or `YOUR_AGENT_SKILLS` blocks deploy.

For example, to inspect an agent from the local oscar-agents checkout:

```
oscar-cli hub deploy pdf-summarizer --local-path ../oscar-agents/crates --preview
```

Default curated source: https://github.com/grycap/oscar-hub/tree/main

##### validate

Run the acceptance tests defined in a curated RO-Crate against a deployed service.

The validator understands the structured acceptance steps currently used in OSCAR Hub RO-Crates, including synchronous `service run`, staged `put-file` / `get-file` flows, waits, and exposed-service HTTP checks with multipart uploads and response media validation.

```
Usage:
  oscar-cli hub validate SERVICE-SLUG [flags]

Flags:
  -c, --cluster string   set the cluster
      --local-path string  use a local directory containing the RO-Crate metadata instead of fetching it from GitHub
      --owner string     GitHub owner that hosts the curated services (default "grycap")
      --path string      subdirectory inside the repository that contains the services
      --print-acceptance-commands  print the acceptance test shell commands instead of executing them
      --ref string       Git reference (branch, tag, or commit) to query (default "main")
  -n, --name string      override the OSCAR service name during validation
      --repo string      GitHub repository that hosts the curated services (default "oscar-hub")

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

### service

Manages the services within a cluster.

#### Subcommands

##### get

Get the definition of a service.

```
Usage:
  oscar-cli service get SERVICE_NAME [flags]

Aliases:
  get, g

Flags:
  -c, --cluster string   set the cluster
  -h, --help             help for get

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### list

List the available services in a cluster.

```
Usage:
  oscar-cli service list [flags]

Aliases:
  list, ls

Flags:
  -c, --cluster string   set the cluster
  -h, --help             help for list

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### delete

Remove a service from the cluster.

```
Usage:
  oscar-cli service delete SERVICE_NAME... [flags]

Aliases:
  delete, d, del, remove, rm

Flags:
  -c, --cluster string   set the cluster
  -h, --help             help for delete

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### run

Invoke a service synchronously (a Serverless backend in the cluster is required).

```
Usage:
  oscar-cli service run SERVICE_NAME {--file-input | --text-input} [flags]

Aliases:
  run, invoke, r

Flags:
  -c, --cluster string      set the cluster
      --decode-output       decode the last base64-encoded line in the response and ignore logs
      --raw                 send input and return output verbatim without base64 processing
  -e, --endpoint string     endpoint of a non registered cluster
  -f, --file-input string   input file for the request
  -H, --header string       header on service invocation (e.g. "Content-Type:application/json")
  -h, --help                help for run
  -o, --output string       file path to store the output
  -i, --text-input string   text input string for the request
  -t, --token string        token of the service


Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

For a native HTTP service, use `--raw` to send the original bytes and receive
the response unchanged. Set the media type expected by the service, for example:

```sh
oscar-cli service run anydoc-http --raw -f document.pdf -H 'Content-Type:application/pdf' -o document.md
```


Examples:
```
  oscar-cli service run my-service -i '{"key":"value"}' -H "Content-Type:application/json"
```

##### logs list

List the logs from a service.

```
Usage:
  oscar-cli service logs list SERVICE_NAME [flags]

Aliases:
  list, ls

Flags:
  -h, --help             help for list
  -s, --status strings   filter by status (Pending, Running, Succeeded or Failed), multiple values can be specified by a comma-separated string

Global Flags:
  -c, --cluster string   set the cluster
      --config string    set the location of the config file (YAML or JSON)
```

##### logs get

Get the logs from a service's job.

```
Usage:
  oscar-cli service logs get SERVICE_NAME [JOB_NAME] [flags]

Aliases:
  get, g

Flags:
  -h, --help              help for get
  -l, --latest            get logs from the most recent job
  -t, --show-timestamps   show timestamps in the logs

Global Flags:
  -c, --cluster string   set the cluster
      --config string    set the location of the config file (YAML or JSON)
```

##### logs delete

Delete a service's job along with its logs.

```
Usage:
  oscar-cli service logs delete SERVICE_NAME {JOB_NAME... | --succeeded | --all} [flags]

Aliases:
  delete, d, del, remove, rm

Flags:
  -a, --all         remove all logs from the service
  -h, --help        help for remove
  -s, --succeeded   remove succeeded logs from the service

Global Flags:
  -c, --cluster string   set the cluster
      --config string    set the location of the config file (YAML or JSON)
```

##### get-file

Get a file from a service's storage provider.

The STORAGE_PROVIDER argument follows the format STORAGE_PROVIDER_TYPE.STORAGE_PROVIDER_NAME,
being the STORAGE_PROVIDER_TYPE one of the three supported storage providers (MinIO, S3 or Onedata)
and the STORAGE_PROVIDER_NAME is the identifier for the provider set in the service's definition.
If STORAGE_PROVIDER is not provided, the first output provider defined in the service is used.
Passing `--download-latest-into[=PATH]` fetches the newest object detected under the provided remote path.
When `PATH` refers to a directory (or ends with a path separator) the file is saved there keeping its original filename.
If `PATH` points to a file (for example, has an extension), that exact local filename is used.
If `REMOTE_PATH` is omitted while using `--download-latest-into`, the default output path configured for that provider is used instead.

File downloads display a progress bar whenever the transfer size is known. Use `--no-progress` to disable the bar.
On success the command prints the absolute path to the downloaded file.

```
Usage:
  oscar-cli service get-file SERVICE_NAME [STORAGE_PROVIDER] [REMOTE_PATH] [LOCAL_FILE] [flags]

Aliases:
  get-file, gf

Flags:
  -c, --cluster string        set the cluster
  -h, --help                  help for get-file
      --download-latest-into[=PATH]
                              download the most recent file (optionally place it inside PATH when it is a directory, or use PATH as the exact filename)
      --no-progress           disable progress bar output

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### put-file

Put a file in a service's storage provider.

The STORAGE_PROVIDER argument follows the format STORAGE_PROVIDER_TYPE.STORAGE_PROVIDER_NAME,
being the STORAGE_PROVIDER_TYPE one of the three supported storage providers (MinIO, S3 or Onedata)
and the STORAGE_PROVIDER_NAME is the identifier for the provider set in the service's definition.
If STORAGE_PROVIDER is not provided, the command defaults to `minio.default`.
If REMOTE_FILE is not provided, the file is uploaded under the input path configured for that provider using the local file name.

File uploads display a progress bar when the local file size is known. Use `--no-progress` to disable the bar.

```
Usage:
  oscar-cli service put-file SERVICE_NAME [STORAGE_PROVIDER] LOCAL_FILE [REMOTE_FILE] [flags]

Aliases:
  put-file, pf

Flags:
  -c, --cluster string   set the cluster
      --no-progress      disable progress bar output
  -h, --help             help for put-file

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

##### list-files

List files from a service's storage provider path.

The STORAGE_PROVIDER argument follows the format STORAGE_PROVIDER_TYPE.STORAGE_PROVIDER_NAME,
being the STORAGE_PROVIDER_TYPE one of the three supported storage providers (MinIO, S3 or Onedata)
and the STORAGE_PROVIDER_NAME is the identifier for the provider set in the service's definition.

```
Usage:
  oscar-cli service list-files SERVICE_NAME STORAGE_PROVIDER REMOTE_PATH [flags]

Aliases:
  list-files, list-file, lsf

Flags:
  -c, --cluster string   set the cluster
  -h, --help             help for list-files

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

### bucket

Inspect and manage OSCAR buckets to review their contents.

#### Subcommands

##### list

List the objects stored in a bucket.

```
Usage:
  oscar-cli bucket list BUCKET_NAME [flags]

Aliases:
  list, ls

Flags:
  -c, --cluster string   set the cluster
  -h, --help             help for list
  -o, --output string    output format (table or json) (default "table")
      --all              automatically retrieve every page of objects
      --limit int        maximum number of objects per request (defaults to server settings)
      --page string      continuation token returned by a previous call
      --prefix string    filter objects by key prefix

Global Flags:
      --config string   set the location of the config file (YAML or JSON)
```

### interactive

Launch an interactive terminal interface to browse OSCAR clusters and services.

```
Usage:
  oscar-cli interactive [flags]

Aliases:
  interactive, ui

Flags:
      --config string   set the location of the config file (YAML or JSON)
  -h, --help            help for interactive
```

While the UI is running you can:

- Press `q` to quit the application.
- Press `r` to refresh services for the selected cluster.
- Use the arrow keys or `Tab` to move between clusters and services. Selecting a service shows its details in the lower pane.
- When viewing buckets, press `Enter` to focus the object list, use `o` to reload objects, `n`/`p` to page through results, and `a` to load every object available.

### version

Print the version.

```
Usage:
  oscar-cli version [flags]

Aliases:
  version, v

Flags:
  -h, --help   help for version
```

### help

Help provides help for any command in the application.
Simply type oscar-cli help [path to command] for full details.

```
Usage:
  oscar-cli help [command] [flags]

Flags:
  -h, --help   help for help
```
